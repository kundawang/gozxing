package datamatrix

import (
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/testutil"
)

// TestDataMatrixReader_AlsoInverted decodes a fixed Data Matrix image and its pixel-by-pixel
// inverted image, checking content, format, result point coordinates and metadata via the shared
// testutil.TestInvertedFile helper.
func TestDataMatrixReader_AlsoInverted(t *testing.T) {
	reader := NewDataMatrixReader()
	testutil.TestInvertedFile(t, reader, "testdata/01.png", "http://google.com/m",
		gozxing.BarcodeFormat_DATA_MATRIX)
}
