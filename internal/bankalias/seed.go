package bankalias

import (
	"context"
	"errors"
	"fmt"

	"exelpa-v2/internal/application"
	"exelpa-v2/internal/models"
)

// BankUsecase — нужды сидирования справочника банков.
type BankUsecase interface {
	FindByName(ctx context.Context, canonicalName string) (*models.Bank, error)
	Create(ctx context.Context, name string, bik *string) (int, error)
}

// Seed обеспечивает наличие в справочнике банков всех канонических названий,
// известных пакету bankalias, создавая недостающие и не создавая повторно уже
// существующие (без учёта регистра) — идемпотентно при повторных запусках.
func Seed(ctx context.Context, banks BankUsecase) error {
	for _, name := range CanonicalNames() {
		if _, err := banks.FindByName(ctx, name); err == nil {
			continue
		} else if !errors.Is(err, application.ErrNotFound) {
			return fmt.Errorf("check bank %q: %w", name, err)
		}
		if _, err := banks.Create(ctx, name, nil); err != nil {
			return fmt.Errorf("seed bank %q: %w", name, err)
		}
	}
	return nil
}
