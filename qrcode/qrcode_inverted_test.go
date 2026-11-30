package qrcode

import (
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/testutil"
)

// TestQRCodeReader_AlsoInverted decodes a fixed QR code image and its pixel-by-pixel inverted
// image, checking content, format, result point coordinates and metadata via the shared
// testutil.TestInvertedFile helper.
func TestQRCodeReader_AlsoInverted(t *testing.T) {
	reader := NewQRCodeReader()
	testutil.TestInvertedFile(t, reader, "testdata/version1.png", "QR Code Symbol",
		gozxing.BarcodeFormat_QR_CODE)
}
