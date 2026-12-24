// Package qr renders the registration QR codes.
package qr

import (
	"bytes"
	_ "embed"
	"fmt"
	"image"
	"image/color"
	"image/draw"
	"image/png"
	"math"

	qrcode "github.com/skip2/go-qrcode"
)

//go:embed logo.png
var logoPNG []byte

const (
	codeSizePx    = 900
	codeCenterPx  = codeSizePx / 2
	logoRadiusPx  = codeSizePx / 10
	badgeRadiusPx = logoRadiusPx + 14
	// halfPx moves a pixel's corner to its center and softens the badge's edge.
	halfPx = 0.5
)

// Render returns a PNG QR code of content with the logo on a white badge.
func Render(content string) ([]byte, error) {
	code, err := qrcode.New(content, qrcode.Highest)
	if err != nil {
		return nil, fmt.Errorf("encode qr code: %w", err)
	}

	logo, err := png.Decode(bytes.NewReader(logoPNG))
	if err != nil {
		return nil, fmt.Errorf("decode qr logo: %w", err)
	}

	canvas := image.NewRGBA(image.Rect(0, 0, codeSizePx, codeSizePx))
	draw.Draw(
		canvas,
		canvas.Bounds(),
		code.Image(codeSizePx),
		image.Pt(0, 0),
		draw.Src,
	)
	drawLogoBadge(canvas, logo)

	var out bytes.Buffer
	if err := png.Encode(&out, canvas); err != nil {
		return nil, fmt.Errorf("encode qr png: %w", err)
	}

	return out.Bytes(), nil
}

func drawLogoBadge(canvas draw.Image, logo image.Image) {
	badge := centeredSquare(badgeRadiusPx)
	draw.DrawMask(
		canvas,
		badge,
		image.White,
		image.Pt(0, 0),
		circleMask(badge),
		badge.Min,
		draw.Over,
	)
	draw.Draw(
		canvas,
		centeredSquare(logoRadiusPx),
		logo,
		logo.Bounds().Min,
		draw.Over,
	)
}

// circleMask is an anti-aliased circle inscribed in its bounds, used as a mask.
type circleMask image.Rectangle

func (m circleMask) ColorModel() color.Model { return color.AlphaModel }

func (m circleMask) Bounds() image.Rectangle { return image.Rectangle(m) }

func (m circleMask) At(x, y int) color.Color {
	dx := float64(x) + halfPx - codeCenterPx
	dy := float64(y) + halfPx - codeCenterPx
	coverage := min(1, max(0, badgeRadiusPx-math.Hypot(dx, dy)+halfPx))

	return color.Alpha{A: uint8(coverage * math.MaxUint8)}
}

func centeredSquare(radius int) image.Rectangle {
	start, end := codeCenterPx-radius, codeCenterPx+radius

	return image.Rect(start, start, end, end)
}
