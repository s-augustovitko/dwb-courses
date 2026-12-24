package countries_test

import (
	"regexp"
	"testing"
	"unicode/utf8"

	"dwb-courses/internal/countries"
)

const countryCount = 242

var (
	countryCodePattern = regexp.MustCompile(`^[A-Z]{2}$`)
	dialCodePattern    = regexp.MustCompile(`^\+[0-9]{1,4}$`)
)

func load(t *testing.T) *countries.Catalog {
	t.Helper()

	catalog, err := countries.Load()
	if err != nil {
		t.Fatalf("Load() error = %v", err)
	}

	return catalog
}

func TestLoadReadsEveryCountryInFileOrder(t *testing.T) {
	t.Parallel()

	list := load(t).List()
	if len(list) != countryCount {
		t.Fatalf("List() has %d countries, want %d", len(list), countryCount)
	}

	tests := []struct {
		name  string
		index int
		want  countries.Country
	}{
		{
			"first in Spanish order",
			0,
			countries.Country{Name: "Afganistán", DialCode: "+93", Code: "AF"},
		},
		{
			"last in Spanish order",
			countryCount - 1,
			countries.Country{Name: "Zimbabue", DialCode: "+263", Code: "ZW"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if list[tt.index] != tt.want {
				t.Errorf(
					"List()[%d] = %+v, want %+v",
					tt.index,
					list[tt.index],
					tt.want,
				)
			}
		})
	}
}

func TestLoadKeepsEveryCountryWellFormed(t *testing.T) {
	t.Parallel()

	codes := map[string]bool{}

	for _, country := range load(t).List() {
		if country.Name == "" || !utf8.ValidString(country.Name) ||
			!countryCodePattern.MatchString(country.Code) ||
			!dialCodePattern.MatchString(country.DialCode) {
			t.Errorf("country %+v is malformed", country)
		}

		if codes[country.Code] {
			t.Errorf("country code %s appears twice", country.Code)
		}

		codes[country.Code] = true
	}
}

func TestListReturnsACopy(t *testing.T) {
	t.Parallel()

	catalog := load(t)
	list := catalog.List()
	list[0].Name = "Cambiado"

	if got := catalog.List()[0].Name; got != "Afganistán" {
		t.Errorf("List()[0].Name after changing a copy = %q, want %q",
			got, "Afganistán")
	}
}

func TestIsDialCode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name string
		code string
		want bool
	}{
		{"Perú", "+51", true},
		{"a code shared by two countries", "+1", true},
		{"the longest code", "+1684", true},
		{"without the plus sign", "51", false},
		{"an unused code", "+999", false},
		{"full-width digits", "+５１", false},
		{"surrounding spaces", " +51 ", false},
		{"empty", "", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := load(t).IsDialCode(tt.code); got != tt.want {
				t.Errorf("IsDialCode(%q) = %v, want %v", tt.code, got, tt.want)
			}
		})
	}
}
