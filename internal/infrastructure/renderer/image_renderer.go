package renderer

import (
	"fmt"
	"image"
	"image/color"
	"image/draw"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"path/filepath"
	"strings"

	"action_deck/internal/domain"

	"github.com/srwiley/oksvg"
	"github.com/srwiley/rasterx"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/font"
	"golang.org/x/image/font/basicfont"
	"golang.org/x/image/math/fixed"
)

type ImageRenderer struct {
	keyWidth  int
	keyHeight int
}

func NewImageRenderer(width, height int) *ImageRenderer {
	return &ImageRenderer{
		keyWidth:  width,
		keyHeight: height,
	}
}

func (r *ImageRenderer) RenderKey(key *domain.Key, dynamicText string) (image.Image, error) {
	img := image.NewRGBA(image.Rect(0, 0, r.keyWidth, r.keyHeight))

	draw.Draw(img, img.Bounds(), &image.Uniform{color.Black}, image.Point{}, draw.Src)

	if key.Icon != nil && key.Icon.Src != "" {
		if err := r.drawIcon(img, key.Icon); err != nil {
			return nil, fmt.Errorf("failed to draw icon: %w", err)
		}
	}

	if key.Label != nil {
		text := dynamicText
		if text == "" {
			text = key.Label.Text
		}

		if text != "" {
			r.drawLabel(img, text, key.Label.Location)
		}
	}

	return img, nil
}

func (r *ImageRenderer) drawIcon(img *image.RGBA, icon *domain.Icon) error {
	if icon.Src == "" {
		return nil
	}

	ext := strings.ToLower(filepath.Ext(icon.Src))

	if ext == ".svg" {
		return r.drawSVGIcon(img, icon)
	}

	return r.drawRasterIcon(img, icon)
}

func (r *ImageRenderer) drawSVGIcon(img *image.RGBA, icon *domain.Icon) error {
	iconSVG, err := oksvg.ReadIcon(icon.Src, oksvg.StrictErrorMode)
	if err != nil {
		return fmt.Errorf("failed to read SVG: %w", err)
	}

	iconSize := icon.Size
	if iconSize == 0 {
		iconSize = 48
	}

	w, h := int(iconSVG.ViewBox.W), int(iconSVG.ViewBox.H)

	if w > 0 && h > 0 {
		scale := float64(iconSize) / float64(w)
		w = iconSize
		h = int(float64(h) * scale)
	} else {
		w, h = iconSize, iconSize
	}

	svgImg := image.NewRGBA(image.Rect(0, 0, w, h))

	scanner := rasterx.NewScannerGV(w, h, svgImg, svgImg.Bounds())
	raster := rasterx.NewDasher(w, h, scanner)

	iconSVG.SetTarget(0, 0, float64(w), float64(h))
	iconSVG.Draw(raster, 1.0)

	centerX := (r.keyWidth - w) / 2
	centerY := (r.keyHeight - h) / 2
	destRect := image.Rect(centerX, centerY, centerX+w, centerY+h)

	draw.Draw(img, destRect, svgImg, image.Point{}, draw.Over)

	return nil
}

func (r *ImageRenderer) drawRasterIcon(img *image.RGBA, icon *domain.Icon) error {
	file, err := os.Open(icon.Src)
	if err != nil {
		return fmt.Errorf("failed to open icon file: %w", err)
	}
	defer file.Close()

	iconImg, _, err := image.Decode(file)
	if err != nil {
		return fmt.Errorf("failed to decode icon: %w", err)
	}

	iconBounds := iconImg.Bounds()
	iconWidth := iconBounds.Dx()
	iconHeight := iconBounds.Dy()

	if icon.Size > 0 && icon.Size < iconWidth {
		scale := float64(icon.Size) / float64(iconWidth)
		iconWidth = icon.Size
		iconHeight = int(float64(iconHeight) * scale)
	}

	centerX := (r.keyWidth - iconWidth) / 2
	centerY := (r.keyHeight - iconHeight) / 2

	destRect := image.Rect(centerX, centerY, centerX+iconWidth, centerY+iconHeight)

	xdraw.NearestNeighbor.Scale(img, destRect, iconImg, iconBounds, draw.Over, nil)

	return nil
}

func (r *ImageRenderer) drawLabel(img *image.RGBA, text string, location domain.LabelLocation) {
	face := basicfont.Face7x13

	d := &font.Drawer{
		Dst:  img,
		Src:  image.NewUniform(color.White),
		Face: face,
	}

	textWidth := font.MeasureString(face, text).Ceil()
	x := (r.keyWidth - textWidth) / 2

	var y int
	switch location {
	case domain.LabelLocationTop:
		y = 15
	case domain.LabelLocationCenter:
		y = r.keyHeight / 2
	case domain.LabelLocationBottom:
		y = r.keyHeight - 10
	default:
		y = r.keyHeight - 10
	}

	d.Dot = fixed.P(x, y)
	d.DrawString(text)
}
