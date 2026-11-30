package gozxing

import (
	"errors"
	"testing"
)

// testMatrixLuminanceSource builds a LuminanceSource from a BitMatrix: black matrix bits map to
// luminance 0 and white bits to 255.
type testMatrixLuminanceSource struct {
	LuminanceSourceBase
	matrix *BitMatrix
}

func newTestMatrixLuminanceSource(matrix *BitMatrix) LuminanceSource {
	return &testMatrixLuminanceSource{
		LuminanceSourceBase{Width: matrix.GetWidth(), Height: matrix.GetHeight()},
		matrix,
	}
}

func (s *testMatrixLuminanceSource) GetRow(y int, row []byte) ([]byte, error) {
	for x := 0; x < s.matrix.GetWidth(); x++ {
		if s.matrix.Get(x, y) {
			row[x] = 0
		} else {
			row[x] = 255
		}
	}
	return row, nil
}

func (s *testMatrixLuminanceSource) GetMatrix() []byte {
	width := s.GetWidth()
	height := s.GetHeight()
	values := make([]byte, width*height)
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			if !s.matrix.Get(x, y) {
				values[y*width+x] = 255
			}
		}
	}
	return values
}

func (s *testMatrixLuminanceSource) Invert() LuminanceSource {
	return LuminanceSourceInvert(s)
}

func (s *testMatrixLuminanceSource) String() string {
	return LuminanceSourceString(s)
}

func NewBinaryBitmapForTest(t *testing.T, matrix *BitMatrix) *BinaryBitmap {
	t.Helper()
	bmp, e := NewBinaryBitmap(NewHybridBinarizer(newTestMatrixLuminanceSource(matrix)))
	if e != nil {
		t.Fatalf("NewBinaryBitmap error: %v", e)
	}
	return bmp
}

// makeDecodeFunc adapts a plain function to the decode callback signature used by
// DecodeWithInversionFallback. Every received image is appended to seenImages.
func makeDecodeFunc(calls *int, results []*Result, errs []error, seenImages *[]*BinaryBitmap) func(*BinaryBitmap, map[DecodeHintType]interface{}) (*Result, error) {
	return func(image *BinaryBitmap, hints map[DecodeHintType]interface{}) (*Result, error) {
		*calls++
		*seenImages = append(*seenImages, image)
		i := *calls - 1
		return results[i], errs[i]
	}
}

func TestDecodeWithInversionFallback_FirstAttemptSucceeds(t *testing.T) {
	matrix, _ := NewSquareBitMatrix(10)
	bmp := NewBinaryBitmapForTest(t, matrix)

	calls := 0
	var seen []*BinaryBitmap
	want := NewResult("ok", nil, nil, BarcodeFormat_QR_CODE)
	decode := makeDecodeFunc(&calls,
		[]*Result{want, nil},
		[]error{nil, nil},
		&seen)

	// No hint: a single decode call, no inverted image built.
	got, e := DecodeWithInversionFallback(bmp, nil, decode)
	if e != nil {
		t.Fatalf("unexpected error: %v", e)
	}
	if got != want {
		t.Fatalf("result mismatch")
	}
	if calls != 1 {
		t.Fatalf("decode called %d times, expect 1", calls)
	}

	// Even with the hint set, success on the first attempt means no retry.
	calls = 0
	hints := map[DecodeHintType]interface{}{DecodeHintType_ALSO_INVERTED: true}
	got, e = DecodeWithInversionFallback(bmp, hints, decode)
	if e != nil || got != want || calls != 1 {
		t.Fatalf("got result=%v err=%v calls=%d", got, e, calls)
	}
}

func TestDecodeWithInversionFallback_NoHintKeepsOriginalError(t *testing.T) {
	matrix, _ := NewSquareBitMatrix(10)
	bmp := NewBinaryBitmapForTest(t, matrix)

	calls := 0
	var seen []*BinaryBitmap
	wantErr := NewNotFoundException()
	decode := makeDecodeFunc(&calls,
		[]*Result{nil, nil},
		[]error{wantErr, nil},
		&seen)

	_, e := DecodeWithInversionFallback(bmp, nil, decode)
	if e != wantErr {
		t.Fatalf("error = %v, expect original NotFoundException", e)
	}
	if calls != 1 {
		t.Fatalf("decode called %d times, expect 1 without hint", calls)
	}
}

func TestDecodeWithInversionFallback_NonReaderExceptionNotMasked(t *testing.T) {
	matrix, _ := NewSquareBitMatrix(10)
	bmp := NewBinaryBitmapForTest(t, matrix)

	calls := 0
	var seen []*BinaryBitmap
	wantErr := errors.New("illegal argument")
	decode := makeDecodeFunc(&calls,
		[]*Result{nil, nil},
		[]error{wantErr, nil},
		&seen)

	hints := map[DecodeHintType]interface{}{DecodeHintType_ALSO_INVERTED: true}
	_, e := DecodeWithInversionFallback(bmp, hints, decode)
	if e != wantErr {
		t.Fatalf("error = %v, expect the non-ReaderException to be returned", e)
	}
	if calls != 1 {
		t.Fatalf("decode called %d times, expect 1 for non-ReaderException", calls)
	}
}

func TestDecodeWithInversionFallback_RetrySucceedsOnInvertedImage(t *testing.T) {
	matrix, _ := NewSquareBitMatrix(10)
	matrix.Set(1, 1)
	bmp := NewBinaryBitmapForTest(t, matrix)

	calls := 0
	var seenImages []*BinaryBitmap
	want := NewResult("inverted", nil, nil, BarcodeFormat_QR_CODE)
	decode := makeDecodeFunc(&calls,
		[]*Result{nil, want},
		[]error{NewNotFoundException(), nil},
		&seenImages)

	hints := map[DecodeHintType]interface{}{DecodeHintType_ALSO_INVERTED: true}
	got, e := DecodeWithInversionFallback(bmp, hints, decode)
	if e != nil {
		t.Fatalf("unexpected error: %v", e)
	}
	if got != want {
		t.Fatalf("result mismatch")
	}
	if calls != 2 {
		t.Fatalf("decode called %d times, expect 2", calls)
	}
	if len(seenImages) != 2 || seenImages[0] != bmp {
		t.Fatalf("first attempt must use the original image")
	}
	if seenImages[1] == bmp {
		t.Fatalf("second attempt must use a new inverted image")
	}
	// The original image must be unchanged.
	orig, e := bmp.GetBlackMatrix()
	if e != nil {
		t.Fatalf("GetBlackMatrix error: %v", e)
	}
	if orig.Get(1, 1) != true {
		t.Fatalf("original image was modified")
	}
}

func TestDecodeWithInversionFallback_BothFailKeepsFirstError(t *testing.T) {
	matrix, _ := NewSquareBitMatrix(10)
	bmp := NewBinaryBitmapForTest(t, matrix)

	calls := 0
	var seen []*BinaryBitmap
	firstErr := NewChecksumException()
	secondErr := NewNotFoundException()
	decode := makeDecodeFunc(&calls,
		[]*Result{nil, nil},
		[]error{firstErr, secondErr},
		&seen)

	hints := map[DecodeHintType]interface{}{DecodeHintType_ALSO_INVERTED: true}
	_, e := DecodeWithInversionFallback(bmp, hints, decode)
	if e != firstErr {
		t.Fatalf("error = %v, expect the first attempt's error to be preserved", e)
	}
	if calls != 2 {
		t.Fatalf("decode called %d times, expect 2", calls)
	}
}

func TestBinaryBitmap_InvertDoesNotModifyOriginal(t *testing.T) {
	matrix, _ := NewSquareBitMatrix(4)
	matrix.SetRegion(0, 0, 2, 2)
	bmp := NewBinaryBitmapForTest(t, matrix)

	inverted, e := bmp.Invert()
	if e != nil {
		t.Fatalf("Invert error: %v", e)
	}
	if inverted == bmp {
		t.Fatalf("Invert must return a new BinaryBitmap")
	}

	origM, e := bmp.GetBlackMatrix()
	if e != nil {
		t.Fatalf("original GetBlackMatrix error: %v", e)
	}
	invM, e := inverted.GetBlackMatrix()
	if e != nil {
		t.Fatalf("inverted GetBlackMatrix error: %v", e)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if origM.Get(x, y) == invM.Get(x, y) {
				t.Fatalf("inverted matrix at (%d,%d) must be the complement", x, y)
			}
		}
	}

	// Inverting twice returns to the original luminance values.
	twice, e := inverted.Invert()
	if e != nil {
		t.Fatalf("second Invert error: %v", e)
	}
	twiceM, e := twice.GetBlackMatrix()
	if e != nil {
		t.Fatalf("twice-inverted GetBlackMatrix error: %v", e)
	}
	for y := 0; y < 4; y++ {
		for x := 0; x < 4; x++ {
			if twiceM.Get(x, y) != origM.Get(x, y) {
				t.Fatalf("double-inverted matrix at (%d,%d) must match original", x, y)
			}
		}
	}
}
