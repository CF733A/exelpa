package importer

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/statement"
)

// ErrStatementImportSessionNotFound - сессия импорта выписки не найдена или
// устарела (например, после перезапуска сервера, т.к. сессии хранятся только
// в памяти)
var ErrStatementImportSessionNotFound = errors.New("сессия импорта не найдена или устарела, загрузите файл заново")

// StatementImportReport - финальный отчёт импорта одного файла (см. capability statement-import)
type StatementImportReport struct {
	Filename     string
	RowsInserted int
	Cancelled    bool
	Error        *string
}

// StatementImportPause - пауза на диалог "новый счёт", ожидающая решения администратора
type StatementImportPause struct {
	SessionID     string
	AccountNumber string
	BankHint      string
	OwnerHint     string
}

// StatementImportOutcome - результат шага обработки: ровно одно из двух полей заполнено
type StatementImportOutcome struct {
	Pause  *StatementImportPause
	Report *StatementImportReport
}

// StatementImportDecision - решение администратора по активной паузе сессии.
// Action - "create" (создать счёт и продолжить) или "cancel" (прекратить импорт файла)
type StatementImportDecision struct {
	Action    string
	OwnerID   *int
	BankID    *int
	IsTransit *bool
}

// StatementImportEngine - session-движок веб-импорта выписок: оборачивает
// уже существующий statement.Service.ProcessFile сессией паузы/возобновления
// на диалог "новый счёт", не меняя сам internal/statement (см. openspec
// design.md decision 1). Сессии хранятся только в памяти процесса (decision
// 3) - персистентности между перезапусками сервера нет.
type StatementImportEngine struct {
	statementSvc *statement.Service
	accounts     AccountUsecase

	mu       sync.Mutex
	sessions map[string]*statementImportSession
}

func NewStatementImportEngine(statementSvc *statement.Service, accounts AccountUsecase) *StatementImportEngine {
	return &StatementImportEngine{
		statementSvc: statementSvc,
		accounts:     accounts,
		sessions:     make(map[string]*statementImportSession),
	}
}

// состояние одной сессии импорта выписки
type statementImportSession struct {
	id               string
	tempDir          string
	files            []string // пути xlsx внутри tempDir, в порядке обработки
	currentIndex     int
	rowsInserted     int
	originalFilename string
	pending          *statement.PendingAccount
}

// StartImport принимает загруженный файл (xlsx или zip, определяется по
// расширению имени файла) и начинает его обработку. Для zip создаёт
// уникальную временную директорию и распаковывает архив через
// statement.Manager.ExtractArchive (переиспользуется только распаковка -
// ArchiveDir/ErrDir TUI-механизма не используются и не вызываются)
func (e *StatementImportEngine) StartImport(ctx context.Context, filename string, data []byte) (*StatementImportOutcome, error) {
	tempDir, err := os.MkdirTemp("", "statement-import-*")
	if err != nil {
		return nil, fmt.Errorf("create temp dir: %w", err)
	}

	files, err := extractSessionFiles(tempDir, filename, data)
	if err != nil {
		_ = os.RemoveAll(tempDir)
		return nil, err
	}

	sess := &statementImportSession{id: newSessionID(), tempDir: tempDir, files: files, originalFilename: filename}
	e.mu.Lock()
	e.sessions[sess.id] = sess
	e.mu.Unlock()

	return e.run(ctx, sess), nil
}

// extractSessionFiles готовит упорядоченный список xlsx-путей сессии внутри
// tempDir: для .xlsx - сам загруженный файл; для .zip - результат рекурсивной
// распаковки (в т.ч. вложенных архивов)
func extractSessionFiles(tempDir, filename string, data []byte) ([]string, error) {
	switch strings.ToLower(filepath.Ext(filename)) {
	case ".xlsx":
		path := filepath.Join(tempDir, "upload.xlsx")
		if err := os.WriteFile(path, data, 0o644); err != nil {
			return nil, fmt.Errorf("write uploaded file: %w", err)
		}
		return []string{path}, nil

	case ".zip":
		archivePath := filepath.Join(tempDir, "upload.zip")
		if err := os.WriteFile(archivePath, data, 0o644); err != nil {
			return nil, fmt.Errorf("write uploaded archive: %w", err)
		}
		extracted, err := statement.NewManager(tempDir, "", "").ExtractArchive(archivePath)
		if err != nil {
			return nil, fmt.Errorf("extract archive: %w", err)
		}
		if len(extracted) == 0 {
			return nil, fmt.Errorf("архив не содержит xlsx-файлов")
		}
		return extracted, nil

	default:
		return nil, fmt.Errorf("неподдерживаемый тип файла: ожидается .xlsx или .zip")
	}
}

// Resolve применяет решение администратора к активной паузе сессии и
// продолжает обработку
func (e *StatementImportEngine) Resolve(ctx context.Context, sessionID string, decision StatementImportDecision) (*StatementImportOutcome, error) {
	e.mu.Lock()
	sess, ok := e.sessions[sessionID]
	e.mu.Unlock()
	if !ok {
		return nil, ErrStatementImportSessionNotFound
	}

	switch decision.Action {
	case "cancel":
		return e.finish(sess, true, ""), nil

	case "create":
		if decision.OwnerID == nil || decision.BankID == nil || decision.IsTransit == nil {
			return nil, fmt.Errorf("%w: owner_id, bank_id и is_transit обязательны", application.ErrValidation)
		}
		pending := sess.pending
		if pending == nil {
			return nil, fmt.Errorf("%w: сессия импорта не ожидает решения", application.ErrValidation)
		}
		if _, err := e.accounts.Create(ctx, pending.AccountNumber, *decision.OwnerID, *decision.BankID, *decision.IsTransit); err != nil {
			return nil, err
		}
		sess.pending = nil
		return e.run(ctx, sess), nil

	default:
		return nil, fmt.Errorf("%w: неизвестное действие %q", application.ErrValidation, decision.Action)
	}
}

// run - основной цикл сессии: обрабатывает файлы списка (по порядку) до его
// конца или до очередной паузы на диалог "новый счёт". После паузы (при
// повторном вызове через Resolve) обработка текущего файла начинается с
// начала - строки, уже сохранённые до паузы, не дублируются благодаря
// дедупликации по IdentityHash внутри statement.Service.
func (e *StatementImportEngine) run(ctx context.Context, sess *statementImportSession) *StatementImportOutcome {
	for sess.currentIndex < len(sess.files) {
		outcome, pending := e.statementSvc.ProcessFile(ctx, sess.files[sess.currentIndex])
		if pending != nil {
			sess.pending = pending
			return &StatementImportOutcome{Pause: &StatementImportPause{
				SessionID:     sess.id,
				AccountNumber: pending.AccountNumber,
				BankHint:      pending.BankHint,
				OwnerHint:     pending.OwnerLabel,
			}}
		}

		sess.rowsInserted += outcome.RowsInserted
		if !outcome.Success() {
			return e.finish(sess, false, outcome.Reason)
		}
		sess.currentIndex++
	}
	return e.finish(sess, false, "")
}

func (e *StatementImportEngine) finish(sess *statementImportSession, cancelled bool, errMsg string) *StatementImportOutcome {
	e.deleteSession(sess.id)
	var errPtr *string
	if errMsg != "" {
		errPtr = &errMsg
	}
	return &StatementImportOutcome{Report: &StatementImportReport{
		Filename:     sess.originalFilename,
		RowsInserted: sess.rowsInserted,
		Cancelled:    cancelled,
		Error:        errPtr,
	}}
}

func (e *StatementImportEngine) deleteSession(id string) {
	e.mu.Lock()
	sess, ok := e.sessions[id]
	delete(e.sessions, id)
	e.mu.Unlock()
	if ok && sess.tempDir != "" {
		_ = os.RemoveAll(sess.tempDir)
	}
}
