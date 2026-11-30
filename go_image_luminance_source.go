package gozxing

import (
	"image"
	"math"
)

func NewBinaryBitmapFromImage(img image.Image) (*BinaryBitmap, error) {
	src := NewLuminanceSourceFromImage(img)
	return NewBinaryBitmap(NewHybridBinarizer(src))
}

type GoImageLuminanceSource struct {
	*RGBLuminanceSource
}

func NewLuminanceSourceFromImage(img image.Image) LuminanceSource {
	rect := img.Bounds()
	width := rect.Max.X - rect.Min.X
	height := rect.Max.Y - rect.Min.Y

	luminance := make([]byte, width*height)
	index := 0
	// Optimize special cases.
	switch img := img.(type) {
	case *image.Gray:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				y := img.GrayAt(x, y).Y
				luminance[index] = y
				index++
			}
		}
	case image.RGBA64Image:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				r, g, b, a := img.RGBA64At(x, y).RGBA()
				lum := (r + 2*g + b) * 255 / (4 * 0xffff)
				luminance[index] = byte((lum*a + (0xffff-a)*255) / 0xffff)
				index++
			}
		}
	default:
		for y := rect.Min.Y; y < rect.Max.Y; y++ {
			for x := rect.Min.X; x < rect.Max.X; x++ {
				r, g, b, a := img.At(x, y).RGBA()
				lum := (r + 2*g + b) * 255 / (4 * 0xffff)
				luminance[index] = byte((lum*a + (0xffff-a)*255) / 0xffff)
				index++
			}
		}
	}

	return &GoImageLuminanceSource{&RGBLuminanceSource{
		LuminanceSourceBase{width, height},
		luminance,
		width,
		height,
		0,
		0,
	}}
}

func (this *GoImageLuminanceSource) Crop(left, top, width, height int) (LuminanceSource, error) {
	cropped, e := this.RGBLuminanceSource.Crop(left, top, width, height)
	if e != nil {
		return nil, e
	}
	return &GoImageLuminanceSource{cropped.(*RGBLuminanceSource)}, nil
}

func (this *GoImageLuminanceSource) Invert() LuminanceSource {
	return LuminanceSourceInvert(this)
}

func (this *GoImageLuminanceSource) IsRotateSupported() bool {
	return true
}

func (this *GoImageLuminanceSource) RotateCounterClockwise() (LuminanceSource, error) {
	width := this.GetWidth()
	height := this.GetHeight()
	top := this.top
	left := this.left
	dataWidth := this.dataWidth
	oldLuminas := this.RGBLuminanceSource.luminances
	newLuminas := make([]byte, width*height)

	for j := 0; j < width; j++ {
		x := left + width - 1 - j
		for i := 0; i < height; i++ {
			y := top + i
			newLuminas[j*height+i] = oldLuminas[y*dataWidth+x]
		}
	}
	return &GoImageLuminanceSource{&RGBLuminanceSource{
		LuminanceSourceBase{height, width},
		newLuminas,
		height,
		width,
		0,
		0,
	}}, nil
}

func (this *GoImageLuminanceSource) RotateCounterClockwise45() (LuminanceSource, error) {
	width := this.GetWidth()
	height := this.GetHeight()

	// A width x height rectangle rotated by 45 degrees fits in a square
	// whose side is (width+height)/sqrt(2). Round up so that every part
	// of the source image is kept.
	side := int(math.Ceil(float64(width+height) / math.Sqrt2))
	newLuminas := make([]byte, side*side)
	// Parts of the new canvas not covered by the source image are white.
	for i := range newLuminas {
		newLuminas[i] = 0xff
	}

	oldLuminas := this.RGBLuminanceSource.luminances
	dataWidth := this.dataWidth
	left := this.left
	top := this.top

	// Rotate counterclockwise about the center of the source image. Each
	// destination pixel is sampled from the source using the inverse
	// (reverse) rotation, so no holes are left inside the rotated image.
	//
	// Pixel centers are at (i+0.5, j+0.5); the canvas center is at
	// (side/2, side/2) and the source center at (width/2, height/2).
	// In image coordinates (y grows downward) a visually counterclockwise
	// rotation by 45 degrees uses
	//   forward: (u', v') = ( u*cos + v*sin, -u*sin + v*cos)
	//   inverse: (u,  v ) = ( u'*cos - v'*sin, u'*sin + v'*cos)
	cos45 := math.Sqrt2 * 0.5
	sin45 := cos45
	halfSide := float64(side) * 0.5
	sourceCenterX := float64(width) * 0.5
	sourceCenterY := float64(height) * 0.5

	for dy := 0; dy < side; dy++ {
		ry := float64(dy) + 0.5 - halfSide
		for dx := 0; dx < side; dx++ {
			rx := float64(dx) + 0.5 - halfSide
			sx := int(math.Floor(sourceCenterX + rx*cos45 - ry*sin45))
			sy := int(math.Floor(sourceCenterY + rx*sin45 + ry*cos45))
			if sx < 0 || sx >= width || sy < 0 || sy >= height {
				continue
			}
			newLuminas[dy*side+dx] = oldLuminas[(top+sy)*dataWidth+left+sx]
		}
	}

	return &GoImageLuminanceSource{&RGBLuminanceSource{
		LuminanceSourceBase{side, side},
		newLuminas,
		side,
		side,
		0,
		0,
	}}, nil
}
