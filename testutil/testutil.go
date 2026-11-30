package testutil

import (
	"image"
	_ "image/jpeg"
	_ "image/png"
	"os"
	"reflect"
	"testing"

	errors "golang.org/x/xerrors"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/common"
)

func ExpandBitMatrix(src *gozxing.BitMatrix, factor int) *gozxing.BitMatrix {
	dst, _ := gozxing.NewBitMatrix(src.GetWidth()*factor, src.GetHeight()*factor)
	for j := 0; j < src.GetHeight(); j++ {
		y := j * factor
		for i := 0; i < src.GetWidth(); i++ {
			x := i * factor
			if src.Get(i, j) {
				dst.SetRegion(x, y, factor, factor)
			}
		}
	}
	return dst
}

func MirrorBitMatrix(src *gozxing.BitMatrix) *gozxing.BitMatrix {
	dst, _ := gozxing.NewBitMatrix(src.GetHeight(), src.GetWidth())
	for j := 0; j < src.GetHeight(); j++ {
		for i := 0; i < src.GetWidth(); i++ {
			if src.Get(i, j) {
				dst.Set(j, i)
			}
		}
	}
	return dst
}

func NewBitArrayFromString(str string) *gozxing.BitArray {
	arr := gozxing.NewBitArray(len(str))
	for i, c := range str {
		if c == '1' {
			arr.Set(i)
		}
	}
	return arr
}

func NewBinaryBitmapFromBitMatrix(matrix *gozxing.BitMatrix) *gozxing.BinaryBitmap {
	src := newTestBitMatrixSource(matrix)
	binarizer := gozxing.NewHybridBinarizer(src)
	bmp, _ := gozxing.NewBinaryBitmap(binarizer)
	return bmp
}

func NewBinaryBitmapFromFile(filename string) *gozxing.BinaryBitmap {
	file, _ := os.Open(filename)
	img, _, _ := image.Decode(file)
	bmp, _ := gozxing.NewBinaryBitmapFromImage(img)
	return bmp
}

// NewInvertedBinaryBitmapFromFile decodes the fixed image file and returns a BinaryBitmap of its
// pixel-by-pixel inverted image: every luminance value becomes (255 - value). The source file and
// any previously decoded bitmap are left untouched.
func NewInvertedBinaryBitmapFromFile(filename string) *gozxing.BinaryBitmap {
	file, _ := os.Open(filename)
	img, _, _ := image.Decode(file)
	src := gozxing.NewLuminanceSourceFromImage(img)
	bmp, _ := gozxing.NewBinaryBitmap(gozxing.NewHybridBinarizer(src.Invert()))
	return bmp
}

// NewInvertedBinaryBitmap returns a BinaryBitmap of the pixel-by-pixel inverted image behind bmp.
// The passed-in bitmap is not modified.
func NewInvertedBinaryBitmap(bmp *gozxing.BinaryBitmap) *gozxing.BinaryBitmap {
	inverted, _ := bmp.Invert()
	return inverted
}

type testBitMatrixSource struct {
	gozxing.LuminanceSourceBase
	matrix *gozxing.BitMatrix
}

func newTestBitMatrixSource(matrix *gozxing.BitMatrix) gozxing.LuminanceSource {
	return &testBitMatrixSource{
		gozxing.LuminanceSourceBase{Width: matrix.GetWidth(), Height: matrix.GetHeight()},
		matrix,
	}
}

func (this *testBitMatrixSource) GetRow(y int, row []byte) ([]byte, error) {
	for x := 0; x < this.matrix.GetWidth(); x++ {
		if this.matrix.Get(x, y) {
			row[x] = 0
		} else {
			row[x] = 255
		}
	}
	return row, nil
}

func (this *testBitMatrixSource) GetMatrix() []byte {
	width := this.GetWidth()
	height := this.GetHeight()
	matrix := make([]byte, width*height)
	for y := 0; y < height; y++ {
		offset := y * width
		for x := 0; x < width; x++ {
			if !this.matrix.Get(x, y) {
				matrix[offset+x] = 255
			}
		}
	}
	return matrix
}

func (this *testBitMatrixSource) Invert() gozxing.LuminanceSource {
	return gozxing.LuminanceSourceInvert(this)
}

func (this *testBitMatrixSource) String() string {
	return gozxing.LuminanceSourceString(this)
}

type DummyGridSampler struct{}

func (s DummyGridSampler) SampleGrid(image *gozxing.BitMatrix, dimensionX, dimensionY int,
	p1ToX, p1ToY, p2ToX, p2ToY, p3ToX, p3ToY, p4ToX, p4ToY float64,
	p1FromX, p1FromY, p2FromX, p2FromY, p3FromX, p3FromY, p4FromX, p4FromY float64) (*gozxing.BitMatrix, error) {
	return nil, errors.New("dummy sampler")
}

func (s DummyGridSampler) SampleGridWithTransform(image *gozxing.BitMatrix,
	dimensionX, dimensionY int, transform *common.PerspectiveTransform) (*gozxing.BitMatrix, error) {
	return nil, errors.New("dummy sampler")
}

func TestFile(t testing.TB, reader gozxing.Reader, file, expectText string,
	expectFormat gozxing.BarcodeFormat, hints map[gozxing.DecodeHintType]interface{},
	metadata map[gozxing.ResultMetadataType]interface{}) {
	t.Helper()
	bmp := NewBinaryBitmapFromFile(file)
	result, e := reader.Decode(bmp, hints)
	if e != nil {
		t.Fatalf("TestFail(%v) reader.Decode failed: %v", file, e)
	}
	if txt := result.GetText(); txt != expectText {
		t.Fatalf("TestFile(%v) = \"%v\", wants \"%v\"", file, txt, expectText)
	}
	if format := result.GetBarcodeFormat(); format != expectFormat {
		t.Fatalf("TestFile(%v) format = %v, wants %v", file, format, expectFormat)
	}

	meta := result.GetResultMetadata()
	for k, v := range metadata {
		m, ok := meta[k]
		if !ok {
			t.Fatalf("TestFile(%v) metadata[%v] not found", file, k)
		}
		if !reflect.DeepEqual(m, v) {
			t.Fatalf("TestFile(%v) metadata[%v] = %#v, wants %#v", file, k, m, v)
		}
	}
}

// TestInvertedFile verifies the DecodeHintType_ALSO_INVERTED behavior against the fixed image file
// and its pixel-by-pixel inverted counterpart. It checks that:
//   - the normal image decodes both without hints and with the inversion hint,
//     producing the expected text, format, result points and orientation metadata;
//   - the inverted image still fails (ReaderException) when the hint is absent, i.e. the
//     default behavior is unchanged;
//   - the inverted image decodes once the hint is set, returning identical text, raw bytes,
//     format, result points and metadata as the decode of the normal image;
//   - the passed-in bitmaps are not modified by the retries.
func TestInvertedFile(t testing.TB, reader gozxing.Reader, file, expectText string,
	expectFormat gozxing.BarcodeFormat) *gozxing.Result {
	t.Helper()
	invertHint := map[gozxing.DecodeHintType]interface{}{
		gozxing.DecodeHintType_ALSO_INVERTED: true,
	}

	normal := NewBinaryBitmapFromFile(file)
	normalMatrix, e := normal.GetBlackMatrix()
	if e != nil {
		t.Fatalf("TestInvertedFile(%v) normal GetBlackMatrix failed: %v", file, e)
	}
	inverted := NewInvertedBinaryBitmapFromFile(file)
	invertedMatrix, e := inverted.GetBlackMatrix()
	if e != nil {
		t.Fatalf("TestInvertedFile(%v) inverted GetBlackMatrix failed: %v", file, e)
	}

	// 1. Normal image: default behavior, with and without the hint.
	normalResult, e := reader.Decode(normal, nil)
	if e != nil {
		t.Fatalf("TestInvertedFile(%v) normal decode failed: %v", file, e)
	}
	assertExpectedResult(t, file, "normal", normalResult, expectText, expectFormat)
	hintedNormalResult, e := reader.Decode(normal, invertHint)
	if e != nil {
		t.Fatalf("TestInvertedFile(%v) hinted normal decode failed: %v", file, e)
	}
	assertExpectedResult(t, file, "hinted normal", hintedNormalResult, expectText, expectFormat)

	// 2. Inverted image without the hint: keep the original failure behavior.
	if _, e := reader.Decode(inverted, nil); e == nil {
		t.Fatalf("TestInvertedFile(%v) inverted image must fail without the ALSO_INVERTED hint", file)
	} else if _, ok := e.(gozxing.ReaderException); !ok {
		t.Fatalf("TestInvertedFile(%v) expected ReaderException without hint, got %T", file, e)
	}

	// 3. Inverted image with the hint: same content, bytes, format, points and metadata.
	invertedResult, e := reader.Decode(inverted, invertHint)
	if e != nil {
		t.Fatalf("TestInvertedFile(%v) hinted inverted decode failed: %v", file, e)
	}
	assertExpectedResult(t, file, "inverted", invertedResult, expectText, expectFormat)
	assertSameDecode(t, file, normalResult, invertedResult)

	// 4. The retries must not mutate either bitmap.
	assertMatrixUnchanged(t, file, "normal", normal, normalMatrix)
	assertMatrixUnchanged(t, file, "inverted", inverted, invertedMatrix)

	return invertedResult
}

func assertExpectedResult(t testing.TB, file, label string, result *gozxing.Result,
	expectText string, expectFormat gozxing.BarcodeFormat) {
	t.Helper()
	if txt := result.GetText(); txt != expectText {
		t.Fatalf("TestInvertedFile(%v) %s text = %q, wants %q", file, label, txt, expectText)
	}
	if format := result.GetBarcodeFormat(); format != expectFormat {
		t.Fatalf("TestInvertedFile(%v) %s format = %v, wants %v", file, label, format, expectFormat)
	}
}

func assertSameDecode(t testing.TB, file string, normal, inverted *gozxing.Result) {
	t.Helper()
	if inverted.GetText() != normal.GetText() {
		t.Fatalf("TestInvertedFile(%v) text differs: normal=%q inverted=%q",
			file, normal.GetText(), inverted.GetText())
	}
	if !reflect.DeepEqual(inverted.GetRawBytes(), normal.GetRawBytes()) {
		t.Fatalf("TestInvertedFile(%v) raw bytes differ: normal=%v inverted=%v",
			file, normal.GetRawBytes(), inverted.GetRawBytes())
	}
	if inverted.GetBarcodeFormat() != normal.GetBarcodeFormat() {
		t.Fatalf("TestInvertedFile(%v) format differs: normal=%v inverted=%v",
			file, normal.GetBarcodeFormat(), inverted.GetBarcodeFormat())
	}
	np, ip := normal.GetResultPoints(), inverted.GetResultPoints()
	if len(np) != len(ip) {
		t.Fatalf("TestInvertedFile(%v) result point count differs: normal=%d inverted=%d",
			file, len(np), len(ip))
	}
	for i := range np {
		if np[i].GetX() != ip[i].GetX() || np[i].GetY() != ip[i].GetY() {
			t.Fatalf("TestInvertedFile(%v) result point %d differs: normal=(%v,%v) inverted=(%v,%v)",
				file, i, np[i].GetX(), np[i].GetY(), ip[i].GetX(), ip[i].GetY())
		}
	}
	if !reflect.DeepEqual(inverted.GetResultMetadata(), normal.GetResultMetadata()) {
		t.Fatalf("TestInvertedFile(%v) metadata differs: normal=%v inverted=%v",
			file, normal.GetResultMetadata(), inverted.GetResultMetadata())
	}
}

func assertMatrixUnchanged(t testing.TB, file, label string, bmp *gozxing.BinaryBitmap, before *gozxing.BitMatrix) {
	t.Helper()
	after, e := bmp.GetBlackMatrix()
	if e != nil {
		t.Fatalf("TestInvertedFile(%v) %s re-read failed: %v", file, label, e)
	}
	if after.GetWidth() != before.GetWidth() || after.GetHeight() != before.GetHeight() {
		t.Fatalf("TestInvertedFile(%v) %s bitmap dimensions changed", file, label)
	}
	for y := 0; y < before.GetHeight(); y++ {
		for x := 0; x < before.GetWidth(); x++ {
			if after.Get(x, y) != before.Get(x, y) {
				t.Fatalf("TestInvertedFile(%v) %s bitmap modified at (%d,%d)", file, label, x, y)
			}
		}
	}
}
