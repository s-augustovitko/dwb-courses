package qr_test

import (
	"bytes"
	"image"
	"image/color"
	"image/png"
	"strings"
	"testing"

	"dwb-courses/internal/qr"
)

const (
	sizePx        = 900
	centerPx      = sizePx / 2
	badgeRadiusPx = 104 // the logo is 180 px wide, the badge 208
)

func TestRenderDrawsAQRCodeWithTheLogoBadge(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{
			"a registration link",
			"https://app.example.test/admin/registrations/0190a1b2",
		},
		{"Unicode text", "Inscripción de José Núñez — ñandú"},
		{"a single character", "a"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			raw, err := qr.Render(tt.content)
			if err != nil {
				t.Fatalf("Render(%q) error = %v", tt.content, err)
			}

			img, err := png.Decode(bytes.NewReader(raw))
			if err != nil {
				t.Fatalf("Render(%q) is not a PNG: %v", tt.content, err)
			}

			if got := img.Bounds(); got != image.Rect(0, 0, sizePx, sizePx) {
				t.Errorf("Render(%q) bounds = %v, want %dx%d",
					tt.content, got, sizePx, sizePx)
			}

			pixels := []struct {
				name string
				x, y int
				want color.Gray
			}{
				{"the quiet zone", 0, 0, color.Gray{Y: 255}},
				{
					"the badge above the logo",
					centerPx,
					centerPx - badgeRadiusPx + 4,
					color.Gray{Y: 255},
				},
				{
					"the badge left of the logo",
					centerPx - badgeRadiusPx + 4,
					centerPx,
					color.Gray{Y: 255},
				},
			}
			for _, p := range pixels {
				t.Run(p.name, func(t *testing.T) {
					t.Parallel()

					got, _ := color.GrayModel.Convert(
						img.At(p.x, p.y),
					).(color.Gray)
					if got != p.want {
						t.Errorf("Render(%q) %s at (%d,%d) = %v, want %v",
							tt.content, p.name, p.x, p.y, got, p.want)
					}
				})
			}
		})
	}
}

func TestRenderRejectsContentItCannotEncode(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		content string
	}{
		{"empty content", ""},
		{"content past the QR capacity", strings.Repeat("a", 3000)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			raw, err := qr.Render(tt.content)
			if err == nil || raw != nil {
				t.Errorf(
					"Render(%d bytes) = %d bytes, %v; want nil and an error",
					len(tt.content),
					len(raw),
					err,
				)
			}
		})
	}
}
