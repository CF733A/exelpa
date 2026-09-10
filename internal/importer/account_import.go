package importer

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/bankalias"
	"exelpa-v2/internal/models"
)

// PauseKind - тип диалога, на который приостановлен HTTP-импорт счетов (см.
// capability account-import)
type PauseKind string

const (
	PauseFormatOwner     PauseKind = "1a"
	PauseFormatTransit   PauseKind = "1b"
	PauseAccountConflict PauseKind = "1c"
	PauseNewOwner        PauseKind = "2"
	PauseNewBank         PauseKind = "3"
)

// ErrImportSessionNotFound - сессия импорта не найдена или устарела
// (например, после перезапуска сервера, т.к. сессии хранятся только в памяти)
var ErrImportSessionNotFound = errors.New("сессия импорта не найдена или устарела, загрузите файл заново")

// AccountImportReport - финальный отчёт импорта одного файла
type AccountImportReport struct {
	Filename        string
	CreatedAccounts int
	SkippedExisting int
	CancelledAtRow  *int
	Error           *string
}

// AccountImportPause - пауза, ожидающая решения администратора
type AccountImportPause struct {
	SessionID string
	Kind      PauseKind
	Row       int

	// 1a/1b/1c: готовый текст диалога (единственная кнопка "ОК")
	Message string

	// 2: предзаполнение формы нового владельца
	OwnerFullName string
	OwnerCompany  string

	// 3: предзаполнение формы нового банка
	BankName string
}

// AccountImportOutcome - результат шага обработки: ровно одно из двух полей заполнено
type AccountImportOutcome struct {
	Pause  *AccountImportPause
	Report *AccountImportReport
}

// AccountImportDecision - решение администратора по активной паузе сессии.
// Для пауз 1a/1b/1c решения не требуется - любой вызов Resolve на такой
// сессии завершает импорт файла (закрытие информационного диалога).
type AccountImportDecision struct {
	// Cancel - кнопка "Отмена" в Диалоге 2/3
	Cancel bool

	// для Диалога 2 (новый владелец) - заполняется ровно один из наборов
	// (FirstName+LastName[+MiddleName]) или CompanyName, как в исходной строке
	FirstName          string
	LastName           string
	MiddleName         string
	CompanyName        string
	ClientGroupID      *int    // выбор существующей группы
	NewClientGroupName *string // создание новой группы с этим названием

	// для Диалога 3 (новый банк)
	BankName string
	Bik      *string
}

// AccountImportEngine - session-движок HTTP-импорта счетов: построчно
// обрабатывает файл, приостанавливаясь на диалоги 1a/1b/1c/2/3 и продолжая по
// вызову Resolve. Сессии хранятся только в памяти процесса (см. openspec
// design.md decision 3) - персистентности между перезапусками сервера нет.
type AccountImportEngine struct {
	owners   *application.OwnerService
	banks    *application.BankService
	groups   *application.ClientGroupService
	accounts AccountUsecase

	mu       sync.Mutex
	sessions map[string]*accountImportSession
}

func NewAccountImportEngine(owners *application.OwnerService, banks *application.BankService, groups *application.ClientGroupService, accounts AccountUsecase) *AccountImportEngine {
	return &AccountImportEngine{
		owners:   owners,
		banks:    banks,
		groups:   groups,
		accounts: accounts,
		sessions: make(map[string]*accountImportSession),
	}
}

// состояние одной сессии импорта
type accountImportSession struct {
	id       string
	filename string
	rows     []RawRow
	nextIdx  int // индекс в rows следующей строки для чтения

	created int
	skipped int

	// строка, ожидающая владельца/банка (nil - активной незавершённой строки нет)
	pendingParsed   *accountImportRow
	resolvedOwnerID int
	resolvedBankID  int

	// активная пауза (пусто, если сессия только начата и ещё не приостанавливалась)
	pendingKind    PauseKind
	pendingRow     int
	pendingMessage string
}

// StartImport разбирает файл и начинает его построчную обработку
func (e *AccountImportEngine) StartImport(ctx context.Context, filename string, data []byte) (*AccountImportOutcome, error) {
	rows, err := ParseReader(bytes.NewReader(data))
	if err != nil {
		return nil, err
	}

	sess := &accountImportSession{id: newSessionID(), filename: filename, rows: rows}
	e.mu.Lock()
	e.sessions[sess.id] = sess
	e.mu.Unlock()

	return e.run(ctx, sess), nil
}

// Resolve применяет решение администратора к активной паузе сессии и
// продолжает обработку
func (e *AccountImportEngine) Resolve(ctx context.Context, sessionID string, decision AccountImportDecision) (*AccountImportOutcome, error) {
	e.mu.Lock()
	sess, ok := e.sessions[sessionID]
	e.mu.Unlock()
	if !ok {
		return nil, ErrImportSessionNotFound
	}

	switch sess.pendingKind {
	case PauseFormatOwner, PauseFormatTransit, PauseAccountConflict:
		row := sess.pendingRow
		return e.finish(sess, &row, sess.pendingMessage), nil

	case PauseNewOwner:
		if decision.Cancel {
			row := sess.pendingRow
			return e.finish(sess, &row, fmt.Sprintf("создание владельца отменено администратором, строка %d", row)), nil
		}
		groupID, err := e.resolveDecisionGroup(ctx, decision)
		if err != nil {
			return nil, err
		}
		middleName, companyName := decision.MiddleName, decision.CompanyName
		ownerID, err := e.owners.Create(ctx, decision.FirstName, decision.LastName, &middleName, &companyName, groupID)
		if err != nil {
			return nil, err
		}
		sess.resolvedOwnerID = ownerID
		return e.run(ctx, sess), nil

	case PauseNewBank:
		if decision.Cancel {
			row := sess.pendingRow
			return e.finish(sess, &row, fmt.Sprintf("создание банка отменено администратором, строка %d", row)), nil
		}
		bankID, err := e.banks.Create(ctx, decision.BankName, decision.Bik)
		if err != nil {
			return nil, err
		}
		sess.resolvedBankID = bankID
		return e.run(ctx, sess), nil

	default:
		return nil, fmt.Errorf("сессия импорта не ожидает решения")
	}
}

func (e *AccountImportEngine) resolveDecisionGroup(ctx context.Context, decision AccountImportDecision) (int, error) {
	if decision.NewClientGroupName != nil {
		return e.groups.Create(ctx, *decision.NewClientGroupName)
	}
	if decision.ClientGroupID != nil {
		return *decision.ClientGroupID, nil
	}
	return 0, fmt.Errorf("%w: не выбрана группа компаний", application.ErrValidation)
}

// run - основной построчный цикл: обрабатывает строки до конца файла или до
// очередной паузы
func (e *AccountImportEngine) run(ctx context.Context, sess *accountImportSession) *AccountImportOutcome {
	for {
		row := sess.pendingParsed
		if row == nil {
			if sess.nextIdx >= len(sess.rows) {
				return e.finish(sess, nil, "")
			}
			raw := sess.rows[sess.nextIdx]
			sess.nextIdx++

			parsed, formatErr := parseAccountImportRow(raw)
			if formatErr != nil {
				kind := PauseFormatOwner
				if formatErr.Column == colTransit {
					kind = PauseFormatTransit
				}
				return e.pauseInfoOnly(sess, kind, raw.Row, dialog1Message(kind, sess.filename, raw.Row, formatErr.Reason))
			}
			if parsed == nil {
				continue // тихий пропуск строки без номеров счетов
			}
			row = parsed
			sess.pendingParsed = row
			sess.resolvedOwnerID = 0
			sess.resolvedBankID = 0
		}

		if sess.resolvedOwnerID == 0 {
			ownerID, found, err := e.findOwner(ctx, row)
			if err != nil {
				return e.errorAbort(sess, row.Row, err)
			}
			if !found {
				return e.pauseNewOwner(sess, row)
			}
			sess.resolvedOwnerID = ownerID
		}

		if sess.resolvedBankID == 0 {
			bankID, found, err := e.findBank(ctx, row.BankName)
			if err != nil {
				return e.errorAbort(sess, row.Row, err)
			}
			if !found {
				return e.pauseNewBank(sess, row)
			}
			sess.resolvedBankID = bankID
		}

		conflictMsg, err := e.processAccounts(ctx, sess, row, sess.resolvedOwnerID, sess.resolvedBankID)
		if err != nil {
			return e.errorAbort(sess, row.Row, err)
		}
		if conflictMsg != "" {
			return e.pauseInfoOnly(sess, PauseAccountConflict, row.Row, conflictMsg)
		}

		// строка полностью обработана - переходим к следующей
		sess.pendingParsed = nil
		sess.resolvedOwnerID = 0
		sess.resolvedBankID = 0
	}
}

// findOwner ищет владельца строки по правилам "владелец = либо ФИО (2-3
// слова), либо компания". Если ФИО непусто, но не разбирается на 2-3 слова,
// владелец считается ненайденным (уходит на Диалог 2, где ФИО редактируется
// администратором вручную) - см. account_import_row.go, splitFullName.
func (e *AccountImportEngine) findOwner(ctx context.Context, row *accountImportRow) (id int, found bool, err error) {
	var lastName, firstName, middleName, companyName string
	if row.IsIndividual {
		var ok bool
		lastName, firstName, middleName, ok = splitFullName(row.FullName)
		if !ok {
			return 0, false, nil
		}
	} else {
		companyName = row.CompanyName
	}

	owner, err := e.owners.FindByNameAndCompany(ctx, firstName, lastName, middleName, companyName)
	if err == nil {
		return owner.ID, true, nil
	}
	if errors.Is(err, application.ErrNotFound) {
		return 0, false, nil
	}
	return 0, false, err
}

func (e *AccountImportEngine) findBank(ctx context.Context, rawName string) (id int, found bool, err error) {
	canonical := bankalias.Normalize(rawName)
	bank, err := e.banks.FindByName(ctx, canonical)
	if err == nil {
		return bank.ID, true, nil
	}
	if errors.Is(err, application.ErrNotFound) {
		return 0, false, nil
	}
	return 0, false, err
}

// processAccounts обрабатывает номера счетов строки: создаёт недостающие,
// пропускает уже импортированные, и останавливает файл (возвращает
// непустое conflictMsg) при конфликте с чужим владельцем/банком
func (e *AccountImportEngine) processAccounts(ctx context.Context, sess *accountImportSession, row *accountImportRow, ownerID, bankID int) (conflictMsg string, err error) {
	for _, number := range row.Accounts {
		existing, ferr := e.accounts.FindByNumber(ctx, number)
		if ferr != nil {
			if !errors.Is(ferr, application.ErrNotFound) {
				return "", ferr
			}
			if _, cerr := e.accounts.Create(ctx, number, ownerID, bankID, row.IsTransit); cerr != nil {
				return "", cerr
			}
			sess.created++
			continue
		}

		if existing.OwnerID == ownerID && existing.BankID == bankID {
			sess.skipped++
			continue
		}

		ownerName, bankName, derr := e.displayOwnerAndBank(ctx, existing.OwnerID, existing.BankID)
		if derr != nil {
			return "", derr
		}
		return fmt.Sprintf(
			"Файл «%s», строка %d: счёт «%s» уже принадлежит другому владельцу/банку (%s · %s). Проверьте через раздел «Счета»",
			sess.filename, row.Row, number, ownerName, bankName,
		), nil
	}
	return "", nil
}

func (e *AccountImportEngine) displayOwnerAndBank(ctx context.Context, ownerID, bankID int) (ownerName, bankName string, err error) {
	owner, err := e.owners.GetByID(ctx, ownerID)
	if err != nil {
		return "", "", err
	}
	bank, err := e.banks.GetByID(ctx, bankID)
	if err != nil {
		return "", "", err
	}
	return displayOwnerName(*owner), bank.Name, nil
}

func displayOwnerName(o models.Owner) string {
	name := strings.TrimSpace(strings.TrimSpace(o.LastName) + " " + strings.TrimSpace(o.FirstName))
	if o.MiddleName != nil && strings.TrimSpace(*o.MiddleName) != "" {
		name = strings.TrimSpace(name + " " + strings.TrimSpace(*o.MiddleName))
	}
	if name != "" {
		return name
	}
	if o.CompanyName != nil {
		return strings.TrimSpace(*o.CompanyName)
	}
	return ""
}

func (e *AccountImportEngine) pauseNewOwner(sess *accountImportSession, row *accountImportRow) *AccountImportOutcome {
	sess.pendingKind = PauseNewOwner
	sess.pendingRow = row.Row
	return &AccountImportOutcome{Pause: &AccountImportPause{
		SessionID:     sess.id,
		Kind:          PauseNewOwner,
		Row:           row.Row,
		OwnerFullName: row.FullName,
		OwnerCompany:  row.CompanyName,
	}}
}

func (e *AccountImportEngine) pauseNewBank(sess *accountImportSession, row *accountImportRow) *AccountImportOutcome {
	sess.pendingKind = PauseNewBank
	sess.pendingRow = row.Row
	return &AccountImportOutcome{Pause: &AccountImportPause{
		SessionID: sess.id,
		Kind:      PauseNewBank,
		Row:       row.Row,
		BankName:  row.BankName,
	}}
}

func (e *AccountImportEngine) pauseInfoOnly(sess *accountImportSession, kind PauseKind, row int, msg string) *AccountImportOutcome {
	sess.pendingKind = kind
	sess.pendingRow = row
	sess.pendingMessage = msg
	return &AccountImportOutcome{Pause: &AccountImportPause{
		SessionID: sess.id,
		Kind:      kind,
		Row:       row,
		Message:   msg,
	}}
}

// errorAbort завершает сессию отчётом об ошибке при неожиданной (не бизнес-)
// ошибке нижележащих зависимостей (например, сбой БД) - такие ошибки не
// описаны как отдельный тип паузы в capability account-import, поэтому файл
// останавливается сразу, без диалога
func (e *AccountImportEngine) errorAbort(sess *accountImportSession, row int, err error) *AccountImportOutcome {
	e.deleteSession(sess.id)
	r := row
	msg := err.Error()
	return &AccountImportOutcome{Report: &AccountImportReport{
		Filename:        sess.filename,
		CreatedAccounts: sess.created,
		SkippedExisting: sess.skipped,
		CancelledAtRow:  &r,
		Error:           &msg,
	}}
}

func (e *AccountImportEngine) finish(sess *accountImportSession, cancelledAtRow *int, errMsg string) *AccountImportOutcome {
	e.deleteSession(sess.id)
	var errPtr *string
	if errMsg != "" {
		errPtr = &errMsg
	}
	return &AccountImportOutcome{Report: &AccountImportReport{
		Filename:        sess.filename,
		CreatedAccounts: sess.created,
		SkippedExisting: sess.skipped,
		CancelledAtRow:  cancelledAtRow,
		Error:           errPtr,
	}}
}

func (e *AccountImportEngine) deleteSession(id string) {
	e.mu.Lock()
	delete(e.sessions, id)
	e.mu.Unlock()
}

// dialog1Message собирает полный текст информационного диалога 1a/1b из
// готового текста конкретной причины (formatErr.Reason)
func dialog1Message(kind PauseKind, filename string, row int, reason string) string {
	switch kind {
	case PauseFormatOwner:
		return fmt.Sprintf("Файл «%s» содержит ошибку в строке %d: %s", filename, row, reason)
	case PauseFormatTransit:
		return fmt.Sprintf("Файл «%s» содержит ошибку в поле транзитности, строка %d: %s", filename, row, reason)
	default:
		return reason
	}
}

func newSessionID() string {
	b := make([]byte, 16)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
