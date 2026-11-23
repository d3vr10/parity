package avatarimg

import (
	"bytes"
	"fmt"
	"image"
	"image/draw"
	"image/jpeg"
	_ "image/gif"
	_ "image/png"
	"crypto/sha256"
	"encoding/hex"
)

const MaxDim = 512
const MaxInputBytes = 2 << 20

func NormalizeJPEG(in []byte) (out []byte, sha string, err error) {
	if len(in) == 0 {
		return nil, "", fmt.Errorf("empty image")
	}
	if len(in) > MaxInputBytes {
		return nil, "", fmt.Errorf("image too large")
	}
	img, _, err := image.Decode(bytes.NewReader(in))
	if err != nil {
		return nil, "", fmt.Errorf("decode: %w", err)
	}
	b := img.Bounds()
	w, h := b.Dx(), b.Dy()
	if w < 16 || h < 16 {
		return nil, "", fmt.Errorf("image too small")
	}
	side := w
	if h < side {
		side = h
	}
	x0 := b.Min.X + (w-side)/2
	y0 := b.Min.Y + (h-side)/2
	cropped := image.NewRGBA(image.Rect(0, 0, side, side))
	draw.Draw(cropped, cropped.Bounds(), img, image.Pt(x0, y0), draw.Src)

	outImg := image.Image(cropped)
	if side > MaxDim {
		outImg = resizeNearest(cropped, MaxDim)
	}
	var buf bytes.Buffer
	if err := jpeg.Encode(&buf, outImg, &jpeg.Options{Quality: 82}); err != nil {
		return nil, "", err
	}
	sum := sha256.Sum256(buf.Bytes())
	return buf.Bytes(), hex.EncodeToString(sum[:]), nil
}

func resizeNearest(src *image.RGBA, dim int) *image.RGBA {
	dst := image.NewRGBA(image.Rect(0, 0, dim, dim))
	sw, sh := src.Bounds().Dx(), src.Bounds().Dy()
	for y := 0; y < dim; y++ {
		for x := 0; x < dim; x++ {
			sx := x * sw / dim
			sy := y * sh / dim
			dst.Set(x, y, src.At(src.Bounds().Min.X+sx, src.Bounds().Min.Y+sy))
		}
	}
	return dst
}
