package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"testing"
	"time"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/auth"
	sessionmw "exelpa-v2/internal/middleware"
	"exelpa-v2/internal/models"
	"exelpa-v2/internal/run"
)

// --- фейковые репозитории (только для HTTP-слоя, без обращения к БД) ---

type fakeAccountRepo struct {
	accounts map[int]*models.Account
	nextID   int
}

func newFakeAccountRepo() *fakeAccountRepo {
	return &fakeAccountRepo{accounts: make(map[int]*models.Account)}
}

func (r *fakeAccountRepo) Create(_ context.Context, account *models.Account) (int, error) {
	r.nextID++
	a := *account
	a.ID = r.nextID
	r.accounts[a.ID] = &a
	return a.ID, nil
}

func (r *fakeAccountRepo) Update(_ context.Context, update application.AccountUpdate) error {
	a, ok := r.accounts[update.ID]
	if !ok {
		return application.ErrNotFound
	}
	if update.Number != nil {
		a.Number = *update.Number
	}
	if update.OwnerID != nil {
		a.OwnerID = *update.OwnerID
	}
	if update.BankID != nil {
		a.BankID = *update.BankID
	}
	if update.IsTransit != nil {
		a.IsTransit = *update.IsTransit
	}
	return nil
}

func (r *fakeAccountRepo) List(ctx context.Context) ([]application.AccountListItem, error) {
	items, _, err := r.ListPage(ctx, application.AccountFilter{}, 0, 0)
	return items, err
}

func (r *fakeAccountRepo) ListPage(_ context.Context, filter application.AccountFilter, limit, offset int) ([]application.AccountListItem, int, error) {
	var ids []int
	for id := range r.accounts {
		ids = append(ids, id)
	}
	// стабильный порядок по id
	for i := 0; i < len(ids); i++ {
		for j := i + 1; j < len(ids); j++ {
			if ids[j] < ids[i] {
				ids[i], ids[j] = ids[j], ids[i]
			}
		}
	}

	var matched []models.Account
	for _, id := range ids {
		a := r.accounts[id]
		if filter.OwnerID != nil && a.OwnerID != *filter.OwnerID {
			continue
		}
		if filter.BankID != nil && a.BankID != *filter.BankID {
			continue
		}
		matched = append(matched, *a)
	}

	total := len(matched)
	if limit > 0 {
		start := offset
		if start > len(matched) {
			start = len(matched)
		}
		end := start + limit
		if end > len(matched) {
			end = len(matched)
		}
		matched = matched[start:end]
	}

	items := make([]application.AccountListItem, 0, len(matched))
	for _, a := range matched {
		items = append(items, application.AccountListItem{Account: a, OwnerName: "Test Owner", BankName: "Test Bank"})
	}
	return items, total, nil
}

func (r *fakeAccountRepo) GetByNumber(_ context.Context, number string) (*models.Account, error) {
	for _, a := range r.accounts {
		if a.Number == number {
			cp := *a
			return &cp, nil
		}
	}
	return nil, application.ErrNotFound
}

func (r *fakeAccountRepo) Delete(_ context.Context, id int) error {
	if _, ok := r.accounts[id]; !ok {
		return application.ErrNotFound
	}
	delete(r.accounts, id)
	return nil
}

// fakeOwnerRepo - минимальная реализация application.OwnerRepository
type fakeOwnerRepo struct {
	owners map[int]*models.Owner
}

func newFakeOwnerRepo(ids ...int) *fakeOwnerRepo {
	r := &fakeOwnerRepo{owners: make(map[int]*models.Owner)}
	for _, id := range ids {
		r.owners[id] = &models.Owner{ID: id, FirstName: "Test", LastName: "Owner"}
	}
	return r
}

func (r *fakeOwnerRepo) Create(context.Context, *models.Owner) (int, error) { return 0, nil }
func (r *fakeOwnerRepo) Update(context.Context, *models.Owner) error        { return nil }
func (r *fakeOwnerRepo) List(context.Context) ([]models.Owner, error)       { return nil, nil }
func (r *fakeOwnerRepo) GetByID(_ context.Context, id int) (*models.Owner, error) {
	o, ok := r.owners[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return o, nil
}
func (r *fakeOwnerRepo) Delete(context.Context, int) error { return nil }
func (r *fakeOwnerRepo) FindByNameAndCompany(context.Context, string, string, string, string) (*models.Owner, error) {
	return nil, application.ErrNotFound
}
func (r *fakeOwnerRepo) ListByClientGroup(context.Context, int) ([]models.Owner, error) {
	return nil, nil
}
func (r *fakeOwnerRepo) ListWithGroup(context.Context, *int) ([]application.OwnerWithGroup, error) {
	return nil, nil
}

// fakeBankRepo - минимальная реализация application.BankRepository
type fakeBankRepo struct {
	banks map[int]*models.Bank
}

func newFakeBankRepo(ids ...int) *fakeBankRepo {
	r := &fakeBankRepo{banks: make(map[int]*models.Bank)}
	for _, id := range ids {
		r.banks[id] = &models.Bank{ID: id, Name: "Test Bank"}
	}
	return r
}

func (r *fakeBankRepo) Create(context.Context, *models.Bank) (int, error) { return 0, nil }
func (r *fakeBankRepo) Update(context.Context, *models.Bank) error        { return nil }
func (r *fakeBankRepo) List(context.Context) ([]models.Bank, error)       { return nil, nil }
func (r *fakeBankRepo) GetByID(_ context.Context, id int) (*models.Bank, error) {
	b, ok := r.banks[id]
	if !ok {
		return nil, application.ErrNotFound
	}
	return b, nil
}
func (r *fakeBankRepo) Delete(context.Context, int) error { return nil }
func (r *fakeBankRepo) FindByName(context.Context, string) (*models.Bank, error) {
	return nil, application.ErrNotFound
}

// --- test setup ---

func newAccountsTestRouter(t *testing.T) (*chiRouterWrapper, *fakeAccountRepo) {
	t.Helper()
	accountRepo := newFakeAccountRepo()
	ownerRepo := newFakeOwnerRepo(1, 2)
	bankRepo := newFakeBankRepo(10, 20)

	app := &run.App{
		Accounts: application.NewAccountService(accountRepo, ownerRepo, bankRepo),
	}
	return newChiRouterWrapper(app), accountRepo
}

// chiRouterWrapper скрывает конкретный тип роутера от остального теста и
// прикладывает валидную тестовую cookie сессии к каждому запросу (маршруты
// /api/* защищены middleware.RequireSession)
type chiRouterWrapper struct {
	handler    http.Handler
	authCookie *http.Cookie
}

// newChiRouterWrapper собирает роутер поверх app, выставляя тестовый JWTSecret
// и подготавливая валидную cookie сессии для запросов через do()
func newChiRouterWrapper(app *run.App) *chiRouterWrapper {
	if app.JWTSecret == "" {
		app.JWTSecret = testJWTSecret
	}
	token, exp := auth.NewToken(1, []byte(app.JWTSecret), time.Hour)
	return &chiRouterWrapper{
		handler:    newRouter(app),
		authCookie: &http.Cookie{Name: sessionmw.CookieName, Value: token, Expires: exp},
	}
}

func (w *chiRouterWrapper) do(req *http.Request) *httptest.ResponseRecorder {
	if w.authCookie != nil {
		req.AddCookie(w.authCookie)
	}
	rec := httptest.NewRecorder()
	w.handler.ServeHTTP(rec, req)
	return rec
}

func decodeJSON[T any](t *testing.T, body *bytes.Buffer) T {
	t.Helper()
	var v T
	if err := json.NewDecoder(body).Decode(&v); err != nil {
		t.Fatalf("decode response body: %v", err)
	}
	return v
}

// --- tests: create ---

func TestHandleAccountsCreate_Success(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	body := `{"owner_id":1,"bank_id":10,"number":"40702810000000000001","is_transit":false}`
	req := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusCreated {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusCreated, rec.Body.String())
	}
	resp := decodeJSON[accountResponse](t, rec.Body)
	if resp.Number != "40702810000000000001" || resp.OwnerID != 1 || resp.BankID != 10 {
		t.Fatalf("unexpected response: %+v", resp)
	}
}

func TestHandleAccountsCreate_OwnerNotFound(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	body := `{"owner_id":999,"bank_id":10,"number":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertErrorBody(t, rec.Body, "владелец не найден")
}

func TestHandleAccountsCreate_BankNotFound(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	body := `{"owner_id":1,"bank_id":999,"number":"1"}`
	req := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertErrorBody(t, rec.Body, "банк не найден")
}

func TestHandleAccountsCreate_NumberNotDigits(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	body := `{"owner_id":1,"bank_id":10,"number":"12a3"}`
	req := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusBadRequest)
	}
	assertErrorBody(t, rec.Body, "номер счёта должен содержать только цифры")
}

func TestHandleAccountsCreate_DuplicateNumber(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	body := `{"owner_id":1,"bank_id":10,"number":"555"}`
	req := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(body))
	if rec := router.do(req); rec.Code != http.StatusCreated {
		t.Fatalf("seed create failed: status=%d body=%s", rec.Code, rec.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodPost, "/api/accounts", bytes.NewBufferString(body))
	rec2 := router.do(req2)
	if rec2.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d", rec2.Code, http.StatusConflict)
	}
	assertErrorBody(t, rec2.Body, "счёт с таким номером уже существует")
}

// --- tests: list ---

func TestHandleAccountsList_FiltersAndPaginates(t *testing.T) {
	router, repo := newAccountsTestRouter(t)
	ctx := context.Background()

	seed := func(number string, ownerID, bankID int) {
		if _, err := repo.Create(ctx, &models.Account{Number: number, OwnerID: ownerID, BankID: bankID}); err != nil {
			t.Fatalf("seed: %v", err)
		}
	}
	seed("1", 1, 10)
	seed("2", 1, 20)
	seed("3", 2, 10)

	req := httptest.NewRequest(http.MethodGet, "/api/accounts?owner_id=1", nil)
	rec := router.do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	resp := decodeJSON[accountListResponse](t, rec.Body)
	if resp.Total != 2 || len(resp.Items) != 2 {
		t.Fatalf("unexpected response: %+v", resp)
	}
	if resp.Page != 1 || resp.PageSize != 20 {
		t.Fatalf("unexpected pagination defaults: page=%d page_size=%d", resp.Page, resp.PageSize)
	}
}

func TestHandleAccountsList_NoFilters(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	req := httptest.NewRequest(http.MethodGet, "/api/accounts", nil)
	rec := router.do(req)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	resp := decodeJSON[accountListResponse](t, rec.Body)
	if resp.Total != 0 || len(resp.Items) != 0 {
		t.Fatalf("expected empty list, got %+v", resp)
	}
}

// --- tests: update ---

func TestHandleAccountsUpdate_Success(t *testing.T) {
	router, repo := newAccountsTestRouter(t)
	id, err := repo.Create(context.Background(), &models.Account{Number: "1", OwnerID: 1, BankID: 10, IsTransit: true})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := `{"number":"999","bank_id":20}`
	req := httptest.NewRequest(http.MethodPut, "/api/accounts/"+strconv.Itoa(id), bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body=%s", rec.Code, rec.Body.String())
	}
	resp := decodeJSON[accountResponse](t, rec.Body)
	if resp.Number != "999" || resp.BankID != 20 || resp.OwnerID != 1 || !resp.IsTransit {
		t.Fatalf("unexpected response (owner_id/is_transit must stay unchanged): %+v", resp)
	}
}

func TestHandleAccountsUpdate_NumberConflict(t *testing.T) {
	router, repo := newAccountsTestRouter(t)
	ctx := context.Background()
	if _, err := repo.Create(ctx, &models.Account{Number: "1", OwnerID: 1, BankID: 10}); err != nil {
		t.Fatalf("seed: %v", err)
	}
	id2, err := repo.Create(ctx, &models.Account{Number: "2", OwnerID: 1, BankID: 10})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := `{"number":"1","bank_id":10}`
	req := httptest.NewRequest(http.MethodPut, "/api/accounts/"+strconv.Itoa(id2), bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusConflict {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusConflict, rec.Body.String())
	}
	assertErrorBody(t, rec.Body, "счёт с таким номером уже существует")
}

func TestHandleAccountsUpdate_NotFound(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	body := `{"number":"1","bank_id":10}`
	req := httptest.NewRequest(http.MethodPut, "/api/accounts/999", bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertErrorBody(t, rec.Body, "счёт не найден")
}

func TestHandleAccountsUpdate_BankNotFound(t *testing.T) {
	router, repo := newAccountsTestRouter(t)
	id, err := repo.Create(context.Background(), &models.Account{Number: "1", OwnerID: 1, BankID: 10})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	body := `{"number":"1","bank_id":999}`
	req := httptest.NewRequest(http.MethodPut, "/api/accounts/"+strconv.Itoa(id), bytes.NewBufferString(body))
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertErrorBody(t, rec.Body, "банк не найден")
}

// --- tests: delete ---

func TestHandleAccountsDelete_Success(t *testing.T) {
	router, repo := newAccountsTestRouter(t)
	id, err := repo.Create(context.Background(), &models.Account{Number: "1", OwnerID: 1, BankID: 10})
	if err != nil {
		t.Fatalf("seed: %v", err)
	}

	req := httptest.NewRequest(http.MethodDelete, "/api/accounts/"+strconv.Itoa(id), nil)
	rec := router.do(req)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d, body=%s", rec.Code, http.StatusNoContent, rec.Body.String())
	}
	if _, ok := repo.accounts[id]; ok {
		t.Fatalf("account %d still present after delete", id)
	}
}

func TestHandleAccountsDelete_NotFound(t *testing.T) {
	router, _ := newAccountsTestRouter(t)

	req := httptest.NewRequest(http.MethodDelete, "/api/accounts/999", nil)
	rec := router.do(req)

	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", rec.Code, http.StatusNotFound)
	}
	assertErrorBody(t, rec.Body, "счёт не найден")
}

// --- helpers ---

func assertErrorBody(t *testing.T, body *bytes.Buffer, wantMsg string) {
	t.Helper()
	resp := decodeJSON[map[string]string](t, body)
	if resp["error"] != wantMsg {
		t.Fatalf("error = %q, want %q", resp["error"], wantMsg)
	}
}
