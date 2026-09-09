package statement

import (
	"testing"

	"github.com/xuri/excelize/v2"
)

const vtbExamplePath = "../../storage/incoming/examples/VTB_example.xlsx"

func openExample(t *testing.T, path string) *excelize.File {
	t.Helper()
	f, err := excelize.OpenFile(path)
	if err != nil {
		t.Fatalf("open %s: %v", path, err)
	}
	t.Cleanup(func() { f.Close() })
	return f
}

func TestVTBParser_Detect(t *testing.T) {
	f := openExample(t, vtbExamplePath)
	p := NewVTBParser()
	if !p.Detect(f) {
		t.Fatal("expected VTB parser to detect the VTB example file")
	}
}

func TestVTBParser_Parse(t *testing.T) {
	f := openExample(t, vtbExamplePath)
	p := NewVTBParser()

	sheets, err := p.Parse(f)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(sheets) != 4 {
		t.Fatalf("expected 4 sheets (one per account), got %d", len(sheets))
	}

	byAccount := map[string]SheetResult{}
	for _, s := range sheets {
		byAccount[s.AccountNumber] = s
	}

	sheet1, ok := byAccount["42109810424610001669"]
	if !ok {
		t.Fatal("expected sheet for account 42109810424610001669")
	}
	if len(sheet1.Rows) != 8 {
		t.Fatalf("expected 8 rows for account 42109810424610001669, got %d", len(sheet1.Rows))
	}
	if sheet1.OwnerRaw == "" || sheet1.OwnerRaw == "null" {
		t.Fatalf("expected a real owner value, got %q", sheet1.OwnerRaw)
	}
	first := sheet1.Rows[0]
	if first.Date != "06.07.2026" || first.DocumentNumber != "992732" {
		t.Fatalf("unexpected first row: %+v", first)
	}
	debitAmount, err := ParseAmount(first.DebitAmount)
	if err != nil {
		t.Fatalf("unexpected error parsing debit amount %q: %v", first.DebitAmount, err)
	}
	if debitAmount != 0 {
		t.Fatalf("expected debit 0 for first row, got %d (raw %q)", debitAmount, first.DebitAmount)
	}
	creditAmount, err := ParseAmount(first.CreditAmount)
	if err != nil {
		t.Fatalf("unexpected error parsing credit amount %q: %v", first.CreditAmount, err)
	}
	if creditAmount != 259092168 {
		t.Fatalf("expected credit amount 259092168 (2590921.68), got %d (raw %q)", creditAmount, first.CreditAmount)
	}

	sheet2, ok := byAccount["40802810724610000517"]
	if !ok {
		t.Fatal("expected sheet for account 40802810724610000517")
	}
	if len(sheet2.Rows) != 38 {
		t.Fatalf("expected 38 rows for account 40802810724610000517, got %d", len(sheet2.Rows))
	}

	sheet3, ok := byAccount["40802156224610000001"]
	if !ok {
		t.Fatal("expected sheet for account 40802156224610000001")
	}
	if len(sheet3.Rows) != 1 {
		t.Fatalf("expected 1 row for account 40802156224610000001, got %d", len(sheet3.Rows))
	}
	transitRow := sheet3.Rows[0]
	if transitRow.Currency != "CNY" {
		t.Fatalf("expected currency CNY for transit row, got %q", transitRow.Currency)
	}
	if transitRow.RurCreditAmount == "" {
		t.Fatal("expected RurCreditAmount to be populated for a transit row")
	}

	sheet4, ok := byAccount["40802156524611000001"]
	if !ok {
		t.Fatal("expected sheet for account 40802156524611000001 (empty account)")
	}
	if len(sheet4.Rows) != 0 {
		t.Fatalf("expected 0 rows for the empty account 40802156524611000001, got %d", len(sheet4.Rows))
	}
}
