package statement

import (
	"errors"
	"testing"

	"github.com/xuri/excelize/v2"
)

type fakeParser struct {
	name    string
	detects bool
}

func (p *fakeParser) Name() string                                  { return p.name }
func (p *fakeParser) Detect(f *excelize.File) bool                  { return p.detects }
func (p *fakeParser) Parse(f *excelize.File) ([]SheetResult, error) { return nil, nil }

func TestResolve_NoMatch(t *testing.T) {
	parsers := []BankParser{&fakeParser{name: "A", detects: false}, &fakeParser{name: "B", detects: false}}
	_, err := Resolve(excelize.NewFile(), parsers)
	if !errors.Is(err, ErrUnknownFormat) {
		t.Fatalf("expected ErrUnknownFormat, got %v", err)
	}
}

func TestResolve_SingleMatch(t *testing.T) {
	parsers := []BankParser{&fakeParser{name: "A", detects: false}, &fakeParser{name: "B", detects: true}}
	p, err := Resolve(excelize.NewFile(), parsers)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Name() != "B" {
		t.Fatalf("expected parser B, got %s", p.Name())
	}
}

func TestResolve_AmbiguousMatch(t *testing.T) {
	parsers := []BankParser{&fakeParser{name: "A", detects: true}, &fakeParser{name: "B", detects: true}}
	_, err := Resolve(excelize.NewFile(), parsers)
	if !errors.Is(err, ErrAmbiguousFormat) {
		t.Fatalf("expected ErrAmbiguousFormat, got %v", err)
	}
}
