package statement

import (
	"testing"
)

const tochkaExamplePath = "../../storage/incoming/examples/Tochka_example.xlsx"

func TestTochkaParser_Detect(t *testing.T) {
	f := openExample(t, tochkaExamplePath)
	p := NewTochkaParser()
	if !p.Detect(f) {
		t.Fatal("expected Tochka parser to detect the Tochka example file")
	}
}

func TestTochkaParser_Parse(t *testing.T) {
	f := openExample(t, tochkaExamplePath)
	p := NewTochkaParser()

	sheets, err := p.Parse(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sheets) != 2 {
		t.Fatalf("expected 2 sheet results (Операции + Выписка), got %d", len(sheets))
	}

	const account = "40802810301500280766"
	for _, s := range sheets {
		if s.AccountNumber != account {
			t.Fatalf("expected account %s, got %q", account, s.AccountNumber)
		}
		if s.OwnerRaw == "" {
			t.Fatal("expected owner to be resolved (directly or cross-sheet) for both formats")
		}
		if len(s.Rows) == 0 {
			t.Fatal("expected at least one row")
		}
	}

	// "Операции" в фикстуре перечисляет 9 операций; "Выписка" за тот же день
	// содержит ещё и входящий перевод (документ 445736), которого нет в
	// "Операции", итого 10 - оба варианта допустимы, важна не точная
	// симметрия количества строк, а то, что операции, встречающиеся в обоих
	// форматах, дают одинаковый IdentityHash (см. ниже)
	for _, s := range sheets {
		if len(s.Rows) < 9 {
			t.Fatalf("expected at least 9 rows, got %d (owner=%q)", len(s.Rows), s.OwnerRaw)
		}
	}

	// сверить, что операции, общие для обоих форматов, дают одинаковый
	// IdentityHash (идемпотентность на уровне БД корректно их дедуплицирует)
	var sets []map[string]bool
	for idx, s := range sheets {
		set := map[string]bool{}
		for _, row := range s.Rows {
			in, err := buildInput(1, row, false)
			if err != nil {
				t.Fatalf("sheet %d: unexpected buildInput error for row %+v: %v", idx, row, err)
			}
			set[in.IdentityHash] = true
		}
		sets = append(sets, set)
	}
	if len(sets) == 2 {
		smaller, larger := sets[0], sets[1]
		if len(larger) < len(smaller) {
			smaller, larger = larger, smaller
		}
		for h := range smaller {
			if !larger[h] {
				t.Errorf("hash %s present in one format but not in the other - formats disagree on a shared operation", h)
			}
		}
	}
}
