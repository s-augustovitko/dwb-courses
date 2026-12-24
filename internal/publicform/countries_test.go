package publicform_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"testing"

	"dwb-courses/internal/apitest"
	"dwb-courses/internal/countries"
)

func TestCountriesAnswersTheCatalog(t *testing.T) {
	t.Parallel()

	app := newApp(t)

	res := app.Do(t, apitest.Request{
		Method: http.MethodGet,
		Path:   countryPath,
		Body:   nil,
		Cookie: nil,
	})
	if res.Status != http.StatusOK || res.Message != successMessage {
		t.Fatalf(
			"GET %s = %d %s, want 200 Success",
			countryPath,
			res.Status,
			res.Message,
		)
	}

	var got []countries.Country
	if err := json.Unmarshal(res.Data, &got); err != nil {
		t.Fatalf("decode countries %s: %v", res.Data, err)
	}

	catalog, err := countries.Load()
	if err != nil {
		t.Fatalf("countries.Load() error = %v", err)
	}

	peru := countries.Country{Name: "Perú", DialCode: "+51", Code: "PE"}
	if !slices.Equal(got, catalog.List()) || !slices.Contains(got, peru) {
		t.Errorf(
			"GET %s answered %d countries (Peru listed: %v), want the %d of the catalog",
			countryPath,
			len(got),
			slices.Contains(got, peru),
			len(catalog.List()),
		)
	}
}
