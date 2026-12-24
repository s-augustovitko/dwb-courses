package publicform_test

import (
	"encoding/json"
	"net/http"
	"slices"
	"strconv"
	"testing"

	"dwb-courses/internal/apitest"
)

type summaryJSON struct {
	ID    string `json:"id"`
	Title string `json:"title"`
}

func TestListAnswersTheEnabledFormsNewestFirst(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		enabled []bool
		want    []int // indexes into the stored forms, oldest first
	}{
		{"no forms", nil, []int{}},
		{"only disabled forms", []bool{false}, []int{}},
		{"enabled and disabled", []bool{true, false, true}, []int{2, 0}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			app := newApp(t)

			stored := make([]summaryJSON, 0, len(tt.enabled))
			for _, enabled := range tt.enabled {
				title := "Curso ñandú " + strconv.Itoa(len(stored))
				id := insertForm(
					t,
					app,
					formRow{
						title:   title,
						enabled: enabled,
						codes:   []string{pen},
					},
				)
				stored = append(
					stored,
					summaryJSON{ID: id.String(), Title: title},
				)
			}

			res := app.Do(t, apitest.Request{
				Method: http.MethodGet,
				Path:   formPath,
				Body:   nil,
				Cookie: nil,
			})
			if res.Status != http.StatusOK || res.Message != successMessage {
				t.Fatalf(
					"GET %s = %d %s, want 200",
					formPath,
					res.Status,
					res.Message,
				)
			}

			var got []summaryJSON
			if err := json.Unmarshal(res.Data, &got); err != nil {
				t.Fatalf("decode forms %s: %v", res.Data, err)
			}

			want := []summaryJSON{}
			for _, i := range tt.want {
				want = append(want, stored[i])
			}

			if !slices.Equal(got, want) {
				t.Errorf("GET %s = %+v, want %+v", formPath, got, want)
			}
		})
	}
}
