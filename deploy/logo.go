package deploy

import (
	"bytes"
	"fmt"
	"image"
	_ "image/gif"
	_ "image/jpeg"
	"image/png"
	"math"

	"github.com/gd-tools/gd-tools/layout"
	"github.com/gd-tools/gd-tools/resource"
	"golang.org/x/image/draw"
)

func LoadLogo(lyt *layout.Layout, fileName string, maxSize int) ([]byte, error) {
	data, err := resource.LoadFile(lyt.FS, fileName)
	if err != nil {
		return nil, fmt.Errorf("read logo file %q: %w", fileName, err)
	}

	src, _, err := image.Decode(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("decode logo data: %w", err)
	}

	b := src.Bounds()
	w, h := b.Dx(), b.Dy()
	if w == 0 || h == 0 {
		return nil, fmt.Errorf("logo has invalid size %dx%d", w, h)
	}

	if w > maxSize || h > maxSize {
		scale := math.Min(float64(maxSize)/float64(w), float64(maxSize)/float64(h))
		w = int(math.Round(float64(w) * scale))
		h = int(math.Round(float64(h) * scale))
	}

	dst := image.NewRGBA(image.Rect(0, 0, w, h))
	draw.CatmullRom.Scale(dst, dst.Bounds(), src, b, draw.Src, nil)

	var buf bytes.Buffer
	if err := png.Encode(&buf, dst); err != nil {
		return nil, fmt.Errorf("encode logo: %w", err)
	}

	return buf.Bytes(), nil
}
