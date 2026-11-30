package oned

import (
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/testutil"
)

// TestCode128Reader_AlsoInverted decodes a fixed Code 128 image and its pixel-by-pixel inverted
// image, checking content, format, result point coordinates and orientation metadata via the
// shared testutil.TestInvertedFile helper.
func TestCode128Reader_AlsoInverted(t *testing.T) {
	reader := NewCode128Reader()
	testutil.TestInvertedFile(t, reader, "testdata/code128/01.png", "005-3379497200006",
		gozxing.BarcodeFormat_CODE_128)
}
