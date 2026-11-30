package gozxing

import (
	"image"
	"image/color"
	"image/draw"
	"math"
	"reflect"
	"testing"
)

type testImage struct {
	rect image.Rectangle
}

func (this *testImage) ColorModel() color.Model {
	return color.RGBAModel
}
func (this *testImage) Bounds() image.Rectangle {
	return this.rect
}
func (this *testImage) At(x, y int) color.Color {
	width := this.rect.Max.X - this.rect.Min.X
	height := this.rect.Max.Y - this.rect.Min.Y
	rgb := xy2rgb(x, y, width, height)
	r := byte((rgb >> 16) & 0xff)
	g := byte((rgb >> 8) & 0xff)
	b := byte(rgb & 0xff)
	return color.RGBA{r, g, b, 0xff}
}

func newTestImage(w, h int) *testImage {
	return &testImage{image.Rect(0, 0, w, h)}
}

func TestNewBinaryBitmapFromImage(t *testing.T) {
	img := newTestImage(15, 10)
	bmp, e := NewBinaryBitmapFromImage(img)
	if e != nil {
		t.Fatalf("NewBinaryBitmapFromImage returns error: %v", e)
	}
	if w, h := bmp.GetWidth(), bmp.GetHeight(); w != 15 || h != 10 {
		t.Fatalf("NewBinaryBitmapFromImage = %vx%v, expect 15x10", w, h)
	}
}

func TestNewLuminanceSourceFromImage(t *testing.T) {
	img := newTestImage(10, 10)
	rgba := image.NewRGBA(img.Bounds())
	draw.Draw(rgba, rgba.Bounds(), img, img.Bounds().Min, draw.Src)
	imgs := []image.Image{img, rgba}
	for _, img := range imgs {

		src := NewLuminanceSourceFromImage(img)

		if _, ok := src.(*GoImageLuminanceSource); !ok {
			t.Fatalf("NewLuminanceSourceFromImage must return *RGBLuminanceSource, %T", src)
		}

		matrix := src.GetMatrix()
		for y := 0; y < 10; y++ {
			for x := 0; x < 10; x++ {
				expect := rgb2lumina(xy2rgb(x, y, 10, 10))
				lumina := matrix[y*10+x]
				if lumina != expect {
					t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
				}
			}
		}
	}
}

func TestNewLuminanceSourceFromGray(t *testing.T) {
	img := newTestImage(10, 10)
	gray := image.NewGray(img.Bounds())
	draw.Draw(gray, gray.Bounds(), img, img.Bounds().Min, draw.Src)
	src := NewLuminanceSourceFromImage(gray)

	if _, ok := src.(*GoImageLuminanceSource); !ok {
		t.Fatalf("NewLuminanceSourceFromImage must return *RGBLuminanceSource, %T", src)
	}

	matrix := src.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			expect := gray.GrayAt(x, y).Y
			lumina := matrix[y*10+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_Crop(t *testing.T) {
	img := newTestImage(20, 20)
	src := NewLuminanceSourceFromImage(img)

	_, e := src.Crop(10, 10, 20, 20)
	if e == nil {
		t.Fatalf("Crop must be error")
	}

	cropped, e := src.Crop(5, 5, 10, 10)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}

	matrix := cropped.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			expect := rgb2lumina(xy2rgb(x+5, y+5, 20, 20))
			lumina := matrix[y*10+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_Invert(t *testing.T) {
	img := newTestImage(10, 10)
	src := NewLuminanceSourceFromImage(img)
	inverted := src.Invert()

	matrix := inverted.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 10; x++ {
			expect := 255 - rgb2lumina(xy2rgb(x, y, 10, 10))
			lumina := matrix[y*10+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise(t *testing.T) {
	img := newTestImage(20, 20)
	src, _ := NewLuminanceSourceFromImage(img).Crop(5, 3, 10, 15)

	if !src.IsRotateSupported() {
		t.Fatalf("IsRotateSupported must be true")
	}

	rotated, e := src.RotateCounterClockwise()
	if e != nil {
		t.Fatalf("RotateCounterClockwise returns error, %v", e)
	}
	if w, h := rotated.GetWidth(), rotated.GetHeight(); w != 15 || h != 10 {
		t.Fatalf("roated size = %v,%v, expect 15,10", w, h)
	}

	matrix := rotated.GetMatrix()
	for y := 0; y < 10; y++ {
		for x := 0; x < 15; x++ {
			oldx := 5 + 10 - 1 - y
			oldy := 3 + x
			expect := rgb2lumina(xy2rgb(oldx, oldy, 20, 20))
			lumina := matrix[y*15+x]
			if lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise45(t *testing.T) {
	img := newTestImage(10, 10)
	src := NewLuminanceSourceFromImage(img)

	rotated, e := src.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("RotateCounterClockwise45 returns error, %v", e)
	}

	// The bounding box of a w x h rectangle rotated by 45 degrees is a
	// square of side ceil((w+h)/sqrt(2)).
	side := int(math.Ceil(float64(10+10) / math.Sqrt2))
	if w, h := rotated.GetWidth(), rotated.GetHeight(); w != side || h != side {
		t.Fatalf("rotated size = %v,%v, expect %v,%v", w, h, side, side)
	}

	// The center of the source image must map to the center of the new
	// (odd-sized) canvas.
	matrix := rotated.GetMatrix()
	center := side / 2
	if lumina := matrix[center*side+center]; lumina != rgb2lumina(xy2rgb(5, 5, 10, 10)) {
		t.Fatalf("center = %v, expect %v", lumina, rgb2lumina(xy2rgb(5, 5, 10, 10)))
	}

	// Every rotated pixel must match an independent reverse-coordinate
	// sample of the source, and uncovered canvas must be white.
	cos45 := math.Sqrt2 * 0.5
	sin45 := cos45
	halfSide := float64(side) * 0.5
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			rx := float64(x) + 0.5 - halfSide
			ry := float64(y) + 0.5 - halfSide
			sx := int(math.Floor(5 + rx*cos45 - ry*sin45))
			sy := int(math.Floor(5 + rx*sin45 + ry*cos45))
			var expect byte = 0xff
			if sx >= 0 && sx < 10 && sy >= 0 && sy < 10 {
				expect = rgb2lumina(xy2rgb(sx, sy, 10, 10))
			}
			if lumina := matrix[y*side+x]; lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise45Crop(t *testing.T) {
	img := newTestImage(20, 20)
	src, e := NewLuminanceSourceFromImage(img).Crop(5, 3, 10, 15)
	if e != nil {
		t.Fatalf("Crop returns error, %v", e)
	}

	rotated, e := src.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("RotateCounterClockwise45 returns error, %v", e)
	}

	side := int(math.Ceil(float64(10+15) / math.Sqrt2))
	if w, h := rotated.GetWidth(), rotated.GetHeight(); w != side || h != side {
		t.Fatalf("rotated size = %v,%v, expect %v,%v", w, h, side, side)
	}

	cos45 := math.Sqrt2 * 0.5
	sin45 := cos45
	halfSide := float64(side) * 0.5
	matrix := rotated.GetMatrix()
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			rx := float64(x) + 0.5 - halfSide
			ry := float64(y) + 0.5 - halfSide
			sx := int(math.Floor(5 + rx*cos45 - ry*sin45)) // crop-relative
			sy := int(math.Floor(7.5 + rx*sin45 + ry*cos45))
			var expect byte = 0xff
			if sx >= 0 && sx < 10 && sy >= 0 && sy < 15 {
				expect = rgb2lumina(xy2rgb(sx+5, sy+3, 20, 20))
			}
			if lumina := matrix[y*side+x]; lumina != expect {
				t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y, lumina, expect)
			}
		}
	}

	// Count covered and blank pixels: the crop is smaller than the original
	// image, so the region outside the crop must be white while the region
	// inside carries the cropped luminances.
	var blank, covered int
	for _, v := range matrix {
		if v == 0xff {
			blank++
		} else {
			covered++
		}
	}
	if blank == 0 || covered == 0 {
		t.Fatalf("cropped rotation blank=%v covered=%v, expect both non-zero", blank, covered)
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise45EdgeCases(t *testing.T) {
	// Zero-sized source must not panic.
	empty := NewLuminanceSourceFromImage(newTestImage(0, 0))
	rotated, e := empty.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("zero-sized RotateCounterClockwise45 returns error, %v", e)
	}
	if w, h := rotated.GetWidth(), rotated.GetHeight(); w != 0 || h != 0 {
		t.Fatalf("zero-sized rotated size = %v,%v, expect 0,0", w, h)
	}

	// Narrow (single column / single row) images must not panic and must
	// use the full bounding box.
	narrow := image.NewGray(image.Rect(0, 0, 1, 10))
	for y := 0; y < 10; y++ {
		narrow.SetGray(0, y, color.Gray{uint8(y * 25)})
	}
	nsrc := NewLuminanceSourceFromImage(narrow)
	nrotated, e := nsrc.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("narrow RotateCounterClockwise45 returns error, %v", e)
	}
	nside := int(math.Ceil(float64(1+10) / math.Sqrt2))
	if w, h := nrotated.GetWidth(), nrotated.GetHeight(); w != nside || h != nside {
		t.Fatalf("narrow rotated size = %v,%v, expect %v,%v", w, h, nside, nside)
	}

	// Repeated rotations must not mutate the original source data.
	img := newTestImage(16, 12)
	src := NewLuminanceSourceFromImage(img)
	before := append([]byte(nil), src.GetMatrix()...)
	first, e := src.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("first RotateCounterClockwise45 returns error, %v", e)
	}
	if _, e := first.RotateCounterClockwise45(); e != nil {
		t.Fatalf("second RotateCounterClockwise45 returns error, %v", e)
	}
	if after := src.GetMatrix(); !reflect.DeepEqual(before, after) {
		t.Fatalf("RotateCounterClockwise45 polluted the original data")
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise45Compatibility(t *testing.T) {
	img := newTestImage(10, 10)
	src := NewLuminanceSourceFromImage(img)

	// Inversion must compose with 45 degree rotation.
	inverted := src.Invert()
	rotated, e := inverted.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("RotateCounterClockwise45 returns error, %v", e)
	}
	side := int(math.Ceil(float64(10+10) / math.Sqrt2))
	matrix := rotated.GetMatrix()
	center := side / 2
	expect := 255 - rgb2lumina(xy2rgb(5, 5, 10, 10))
	if lumina := matrix[center*side+center]; lumina != expect {
		t.Fatalf("inverted center = %v, expect %v", lumina, expect)
	}

	// The rotated source must still work with a binarizer.
	bmp, e := NewBinaryBitmapFromImage(img)
	if e != nil {
		t.Fatalf("NewBinaryBitmapFromImage returns error, %v", e)
	}
	rotatedBmp, e := bmp.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("BinaryBitmap.RotateCounterClockwise45 returns error, %v", e)
	}
	if w, h := rotatedBmp.GetWidth(), rotatedBmp.GetHeight(); w != side || h != side {
		t.Fatalf("binary bitmap rotated size = %v,%v, expect %v,%v", w, h, side, side)
	}
	if _, e := rotatedBmp.GetBlackMatrix(); e != nil {
		t.Fatalf("GetBlackMatrix returns error, %v", e)
	}
}

func TestGoImageLuminanceSource_RotateCounterClockwise45GrayRamp(t *testing.T) {
	// Fixed grayscale ramp: luminance increases by one per column.
	img := image.NewGray(image.Rect(0, 0, 32, 32))
	for y := 0; y < 32; y++ {
		for x := 0; x < 32; x++ {
			img.SetGray(x, y, color.Gray{uint8(x * 8)})
		}
	}
	src := NewLuminanceSourceFromImage(img)
	rotated, e := src.RotateCounterClockwise45()
	if e != nil {
		t.Fatalf("RotateCounterClockwise45 returns error, %v", e)
	}

	side := int(math.Ceil(float64(32+32) / math.Sqrt2))
	if w, h := rotated.GetWidth(), rotated.GetHeight(); w != side || h != side {
		t.Fatalf("rotated size = %v,%v, expect %v,%v", w, h, side, side)
	}

	// Build the expected result with an independent reverse rotation of
	// the source about its center. At exactly 45 degrees cos and sin are
	// equal; use one constant for both so the diagonal is sampled exactly.
	half := float64(side) / 2
	k := math.Sqrt2 / 2
	expect := make([]byte, side*side)
	for i := range expect {
		expect[i] = 0xff
	}
	for y := 0; y < side; y++ {
		for x := 0; x < side; x++ {
			dx := (float64(x) + 0.5) - half
			dy := (float64(y) + 0.5) - half
			// A point in the rotated canvas maps back to the source by the
			// inverse of a counterclockwise rotation.
			sx := int(math.Floor(16 + dx*k - dy*k))
			sy := int(math.Floor(16 + dx*k + dy*k))
			if sx >= 0 && sx < 32 && sy >= 0 && sy < 32 {
				expect[y*side+x] = uint8(sx * 8)
			}
		}
	}

	matrix := rotated.GetMatrix()
	if !reflect.DeepEqual(matrix, expect) {
		for y := 0; y < side; y++ {
			for x := 0; x < side; x++ {
				if matrix[y*side+x] != expect[y*side+x] {
					t.Fatalf("matrix[%v,%v] = %v, expect %v", x, y,
						matrix[y*side+x], expect[y*side+x])
				}
			}
		}
	}

	// The center of the 32x32 source (pixel 16,16) must land on the center
	// of the rotated canvas.
	center := side / 2
	if lumina := matrix[center*side+center]; lumina != uint8(16*8) {
		t.Fatalf("center = %v, expect %v", lumina, uint8(16*8))
	}

	// The blank corners of the canvas must be white.
	if matrix[0] != 0xff || matrix[side-1] != 0xff ||
		matrix[(side-1)*side] != 0xff || matrix[side*side-1] != 0xff {
		t.Fatalf("canvas corners must be white: %v %v %v %v",
			matrix[0], matrix[side-1], matrix[(side-1)*side], matrix[side*side-1])
	}
}
