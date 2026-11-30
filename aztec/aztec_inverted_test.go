package aztec

import (
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/testutil"
)

// TestAztecReader_AlsoInverted decodes a fixed Aztec image and its pixel-by-pixel inverted image,
// checking content, format, result point coordinates and metadata via the shared
// testutil.TestInvertedFile helper.
func TestAztecReader_AlsoInverted(t *testing.T) {
	reader := NewAztecReader()
	testutil.TestInvertedFile(t, reader, "testdata/aztec-1/hello.png", "hello",
		gozxing.BarcodeFormat_AZTEC)
}
