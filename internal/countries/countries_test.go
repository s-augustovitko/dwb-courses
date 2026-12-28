package countries_test

import (
	"regexp"
	"slices"
	"testing"
	"unicode/utf8"

	"dwb-courses/internal/countries"
)

const countryCount = 250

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

	seen := map[countries.Country]bool{}

	for _, country := range load(t).List() {
		if country.Name == "" || !utf8.ValidString(country.Name) ||
			!countryCodePattern.MatchString(country.Code) ||
			!dialCodePattern.MatchString(country.DialCode) {
			t.Errorf("country %+v is malformed", country)
		}

		if seen[country] {
			t.Errorf("country %+v appears twice", country)
		}

		seen[country] = true
	}
}

func TestLoadGivesEachCountryItsDialCodes(t *testing.T) {
	t.Parallel()

	list := load(t).List()

	tests := []struct {
		name    string
		country string
		want    []string
	}{
		{"one code", "PE", []string{"+51"}},
		{"area code after +1", "KY", []string{"+1345"}},
		{"code of a larger country", "VA", []string{"+39"}},
		{"territory of New Zealand", "PN", []string{"+64"}},
		{"two area codes", "PR", []string{"+1787", "+1939"}},
		{"three area codes", "DO", []string{"+1809", "+1829", "+1849"}},
		{"Jamaica's two area codes", "JM", []string{"+1658", "+1876"}},
		{"Curaçao", "CW", []string{"+599"}},
		{"Caribbean Netherlands", "BQ", []string{"+599"}},
		{"Sint Maarten", "SX", []string{"+1721"}},
		{"Kosovo", "XK", []string{"+383"}},
		{"Western Sahara", "EH", []string{"+212"}},
		{"dissolved Netherlands Antilles", "AN", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			var got []string

			for _, country := range list {
				if country.Code == tt.country {
					got = append(got, country.DialCode)
				}
			}

			if !slices.Equal(got, tt.want) {
				t.Errorf("dial codes of %s = %v, want %v",
					tt.country, got, tt.want)
			}
		})
	}
}

func TestLoadListsTheMainCountryOfASharedDialCodeFirst(t *testing.T) {
	t.Parallel()

	first := map[string]string{}

	for _, country := range load(t).List() {
		if first[country.DialCode] == "" {
			first[country.DialCode] = country.Code
		}
	}

	tests := []struct {
		dialCode string
		want     string
	}{
		{"+1", "US"},
		{"+7", "RU"},
		{"+39", "IT"},
		{"+44", "GB"},
		{"+47", "NO"},
		{"+61", "AU"},
		{"+64", "NZ"},
		{"+212", "MA"},
		{"+262", "RE"},
		{"+358", "FI"},
		{"+500", "FK"},
		{"+590", "GP"},
		{"+599", "CW"},
	}
	for _, tt := range tests {
		t.Run(tt.dialCode, func(t *testing.T) {
			t.Parallel()

			if got := first[tt.dialCode]; got != tt.want {
				t.Errorf("first country of %s = %q, want %q",
					tt.dialCode, got, tt.want)
			}
		})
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
		{"an area code without +1", "+345", false},
		{"a satellite network", "+872", false},
		{"a reserved code never used", "+379", false},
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
