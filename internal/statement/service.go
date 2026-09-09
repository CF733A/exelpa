package statement

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/xuri/excelize/v2"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
	"exelpa-v2/internal/ownername"
)

// нужды сервиса: список владельцев для нормализованного сопоставления
type OwnerLister interface {
	List(ctx context.Context) ([]models.Owner, error)
}

// нужды сервиса: поиск/создание счёта
type AccountResolver interface {
	FindByNumber(ctx context.Context, number string) (*models.Account, error)
	Create(ctx context.Context, number string, ownerID, bankID int, isTransit bool) (int, error)
}

// нужды сервиса: сохранение одной строки операции
type RowSaver interface {
	Save(ctx context.Context, isTransit bool, in application.TransactionInput) (inserted bool, err error)
}

// зависимости сервиса
type Deps struct {
	Owners   OwnerLister
	Accounts AccountResolver
	Rows     RowSaver
}

// результат обработки файла; Reason непусто при неуспехе
type FileOutcome struct {
	RowsInserted int
	Reason       string
}

func (o FileOutcome) Success() bool { return o.Reason == "" }

// запрос на создание счёта, приостанавливающий обработку файла
type PendingAccount struct {
	AccountNumber string
	OwnerID       int
	OwnerLabel    string
	BankHint      string // каноническое имя банка, определённое парсером (подсказка для выбора в диалоге)
}

// сервис обработки выписок
type Service struct {
	deps    Deps
	parsers []BankParser
}

func NewService(deps Deps, parsers []BankParser) *Service {
	return &Service{deps: deps, parsers: parsers}
}

// ProcessFile открывает и разбирает xlsx-файл path, сохраняя строки операций.
// Если внутри встречен ещё не существующий счёт — возвращает pending != nil,
// а outcome нужно игнорировать: обработка файла не завершена. Вызывающий
// должен либо создать счёт и вызвать ProcessFile повторно с тем же path
// (уже сохранённые строки идемпотентно не дублируются, см. IdentityHash),
// либо считать файл ошибочным и не вызывать ProcessFile для него снова.
func (s *Service) ProcessFile(ctx context.Context, path string) (FileOutcome, *PendingAccount) {
	f, err := excelize.OpenFile(path)
	if err != nil {
		return FileOutcome{Reason: fmt.Sprintf("не удалось открыть файл: %v", err)}, nil
	}
	defer f.Close()

	parser, err := Resolve(f, s.parsers)
	if err != nil {
		return FileOutcome{Reason: err.Error()}, nil
	}

	sheets, err := parser.Parse(f)
	if err != nil {
		return FileOutcome{Reason: fmt.Sprintf("ошибка парсинга (%s): %v", parser.Name(), err)}, nil
	}

	return s.processSheets(ctx, parser.Name(), sheets)
}

// processSheets — чистая логика разрешения владельца/счёта и сохранения
// строк поверх уже разобранных данных, без файловых операций.
func (s *Service) processSheets(ctx context.Context, bankName string, sheets []SheetResult) (FileOutcome, *PendingAccount) {
	candidates, err := s.ownerCandidates(ctx)
	if err != nil {
		return FileOutcome{Reason: fmt.Sprintf("не удалось загрузить владельцев: %v", err)}, nil
	}

	inserted := 0
	for _, sheet := range sheets {
		if len(sheet.Rows) == 0 {
			// пустой по операциям лист/счёт — пропуск целиком, включая проверку владельца
			continue
		}

		if IsBlank(sheet.OwnerRaw) {
			return FileOutcome{RowsInserted: inserted, Reason: fmt.Sprintf("счёт %s: владелец не заполнен", sheet.AccountNumber)}, nil
		}
		owner, ok := ownername.Match(sheet.OwnerRaw, candidates)
		if !ok {
			return FileOutcome{RowsInserted: inserted, Reason: fmt.Sprintf("счёт %s: владелец %q не найден в базе", sheet.AccountNumber, sheet.OwnerRaw)}, nil
		}

		account, err := s.deps.Accounts.FindByNumber(ctx, sheet.AccountNumber)
		if err != nil {
			if errors.Is(err, application.ErrNotFound) {
				// строки, уже сохранённые до этого момента (в предыдущих
				// листах этого файла), не откатываются - но обработка файла
				// приостанавливается здесь, а не завершается, поэтому
				// накопленный inserted пока не возвращается как итог файла
				return FileOutcome{}, &PendingAccount{
					AccountNumber: sheet.AccountNumber,
					OwnerID:       owner.ID,
					OwnerLabel:    ownerLabel(owner),
					BankHint:      bankName,
				}
			}
			return FileOutcome{RowsInserted: inserted, Reason: fmt.Sprintf("счёт %s: %v", sheet.AccountNumber, err)}, nil
		}

		for _, row := range sheet.Rows {
			in, rerr := buildInput(account.ID, row, account.IsTransit)
			if rerr != nil {
				return FileOutcome{RowsInserted: inserted, Reason: fmt.Sprintf("счёт %s: %v", sheet.AccountNumber, rerr)}, nil
			}
			wasInserted, err := s.deps.Rows.Save(ctx, account.IsTransit, in)
			if err != nil {
				return FileOutcome{RowsInserted: inserted, Reason: fmt.Sprintf("счёт %s: %v", sheet.AccountNumber, err)}, nil
			}
			if wasInserted {
				inserted++
			}
		}
	}

	return FileOutcome{RowsInserted: inserted}, nil
}

func (s *Service) ownerCandidates(ctx context.Context) ([]ownername.Candidate, error) {
	owners, err := s.deps.Owners.List(ctx)
	if err != nil {
		return nil, err
	}
	candidates := make([]ownername.Candidate, len(owners))
	for i, o := range owners {
		c := ownername.Candidate{ID: o.ID, FirstName: o.FirstName, LastName: o.LastName}
		if o.MiddleName != nil {
			c.MiddleName = *o.MiddleName
		}
		if o.CompanyName != nil {
			c.CompanyName = *o.CompanyName
		}
		candidates[i] = c
	}
	return candidates, nil
}

func ownerLabel(c ownername.Candidate) string {
	name := strings.TrimSpace(strings.TrimSpace(c.LastName) + " " + strings.TrimSpace(c.FirstName))
	if name != "" {
		return name
	}
	return c.CompanyName
}

// buildInput валидирует обязательность полей строки (все поля модели,
// кроме того что каждая из парных сумм допустимо равна нулю) и типизирует
// сумму/дату; isTransit определяет, требуются ли Currency/RurDebitAmount/
// RurCreditAmount.
func buildInput(accountID int, row Row, isTransit bool) (application.TransactionInput, error) {
	var missing []string
	check := func(name, val string) {
		if IsBlank(val) {
			missing = append(missing, name)
		}
	}
	check("Date", row.Date)
	check("DocumentNumber", row.DocumentNumber)
	check("CounterpartyName", row.CounterpartyName)
	check("CounterpartyINN", row.CounterpartyINN)
	check("CounterpartyBIK", row.CounterpartyBIK)
	check("CounterpartyAccount", row.CounterpartyAccount)
	check("Purpose", row.Purpose)
	if isTransit {
		check("Currency", row.Currency)
	}
	if len(missing) > 0 {
		return application.TransactionInput{}, fmt.Errorf("незаполненные поля: %s", strings.Join(missing, ", "))
	}

	date, err := time.Parse("02.01.2006", strings.TrimSpace(row.Date))
	if err != nil {
		return application.TransactionInput{}, fmt.Errorf("некорректная дата %q: %w", row.Date, err)
	}
	debit, err := parseAmountOrZero(row.DebitAmount)
	if err != nil {
		return application.TransactionInput{}, fmt.Errorf("некорректная сумма дебета %q: %w", row.DebitAmount, err)
	}
	credit, err := parseAmountOrZero(row.CreditAmount)
	if err != nil {
		return application.TransactionInput{}, fmt.Errorf("некорректная сумма кредита %q: %w", row.CreditAmount, err)
	}
	if IsBlank(row.DebitAmount) && IsBlank(row.CreditAmount) {
		return application.TransactionInput{}, fmt.Errorf("незаполненные поля: DebitAmount, CreditAmount")
	}

	documentNumber := strings.TrimSpace(row.DocumentNumber)
	in := application.TransactionInput{
		AccountID:           accountID,
		Date:                date,
		DocumentNumber:      documentNumber,
		CounterpartyName:    strings.TrimSpace(row.CounterpartyName),
		CounterpartyINN:     strings.TrimSpace(row.CounterpartyINN),
		CounterpartyBIK:     strings.TrimSpace(row.CounterpartyBIK),
		CounterpartyAccount: strings.TrimSpace(row.CounterpartyAccount),
		DebitAmount:         debit,
		CreditAmount:        credit,
		Purpose:             strings.TrimSpace(row.Purpose),
	}

	if isTransit {
		rurDebit, err := parseAmountOrZero(row.RurDebitAmount)
		if err != nil {
			return application.TransactionInput{}, fmt.Errorf("некорректная рублёвая сумма дебета %q: %w", row.RurDebitAmount, err)
		}
		rurCredit, err := parseAmountOrZero(row.RurCreditAmount)
		if err != nil {
			return application.TransactionInput{}, fmt.Errorf("некорректная рублёвая сумма кредита %q: %w", row.RurCreditAmount, err)
		}
		if IsBlank(row.RurDebitAmount) && IsBlank(row.RurCreditAmount) {
			return application.TransactionInput{}, fmt.Errorf("незаполненные поля: RurDebitAmount, RurCreditAmount")
		}
		in.Currency = strings.TrimSpace(row.Currency)
		in.RurDebitAmount = rurDebit
		in.RurCreditAmount = rurCredit
	}

	in.IdentityHash = IdentityHash(accountID, date, documentNumber)
	return in, nil
}
