package tui

import (
	"testing"

	"exelpa-v2/internal/models"
)

func TestOwnerDisplayName(t *testing.T) {
	company := "ООО Ромашка"
	blank := "   "

	cases := []struct {
		name  string
		owner models.Owner
		want  string
	}{
		{
			name:  "full name present",
			owner: models.Owner{FirstName: "Ivan", LastName: "Ivanov", CompanyName: &company},
			want:  "Ivanov Ivan",
		},
		{
			name:  "name missing, company present",
			owner: models.Owner{FirstName: "", LastName: "", CompanyName: &company},
			want:  company,
		},
		{
			name:  "name missing, no company",
			owner: models.Owner{FirstName: "", LastName: ""},
			want:  "",
		},
		{
			name:  "name blank after trim, company present",
			owner: models.Owner{FirstName: " ", LastName: " ", CompanyName: &company},
			want:  company,
		},
		{
			name:  "name missing, company blank",
			owner: models.Owner{FirstName: "", LastName: "", CompanyName: &blank},
			want:  "",
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ownerDisplayName(tc.owner); got != tc.want {
				t.Errorf("ownerDisplayName(%+v) = %q, want %q", tc.owner, got, tc.want)
			}
		})
	}
}
