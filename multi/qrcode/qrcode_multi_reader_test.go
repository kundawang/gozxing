package qrcode

import (
	"reflect"
	"sort"
	"testing"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/testutil"
)

var qrstr = "" +
	"##############      ##  ##  ##############        ##############      ##  ##  ##############\n" +
	"##          ##          ##  ##          ##        ##          ##          ##  ##          ##\n" +
	"##  ######  ##  ##  ##      ##  ######  ##        ##  ######  ##  ##  ##      ##  ######  ##\n" +
	"##  ######  ##          ##  ##  ######  ##        ##  ######  ##          ##  ##  ######  ##\n" +
	"##  ######  ##    ##  ####  ##  ######  ##        ##  ######  ##    ##  ####  ##  ######  ##\n" +
	"##          ##    ######    ##          ##        ##          ##    ######    ##          ##\n" +
	"##############  ##  ##  ##  ##############        ##############  ##  ##  ##  ##############\n" +
	"                ##  ##                                            ##  ##                    \n" +
	"######  ##########  ##  ######      ##            ######  ##########  ##  ######      ##    \n" +
	"  ##  ##        ########  ##  ##      ####          ##  ##        ########  ##  ##      ####\n" +
	"##    ####  ##  ########  ######  ########        ##    ####  ##  ########  ######  ########\n" +
	"    ####  ##  ####    ######  ####    ##              ####  ##  ####    ######  ####    ##  \n" +
	"        ##  ##    ##  ##  ######                          ##  ##    ##  ##  ######          \n" +
	"                ##  ##      ####    ######                        ##  ##      ####    ######\n" +
	"##############  ##  ##  ##      ##  ######        ##############  ##  ##  ##      ##  ######\n" +
	"##          ##  ######      ######    ####        ##          ##  ######      ######    ####\n" +
	"##  ######  ##  ####    ##  ##        ####        ##  ######  ##  ####    ##  ##        ####\n" +
	"##  ######  ##    ######  ##  ##    ####          ##  ######  ##    ######  ##  ##    ####  \n" +
	"##  ######  ##  ########  ####  ##  ##  ##        ##  ######  ##  ########  ####  ##  ##  ##\n" +
	"##          ##  ##  ########    ##    ##          ##          ##  ##  ########    ##    ##  \n" +
	"##############  ########  ######      ####        ##############  ########  ######      ####\n"

func TestNewSAComparator(t *testing.T) {
	r1 := gozxing.NewResult("r1", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	r2 := gozxing.NewResult("r2", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	r3 := gozxing.NewResult("r3", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	r1.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (0<<4)+2)
	r2.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (1<<4)+2)
	r3.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (2<<4)+2)

	results := []*gozxing.Result{r3, r1, r2}
	sort.Slice(results, newSAComparator(results))

	wants := []*gozxing.Result{r1, r2, r3}
	if !reflect.DeepEqual(results, wants) {
		t.Fatalf("sorted results %v, wants %v", results, wants)
	}
}

func resultsContains(results []*gozxing.Result, str string) bool {
	for _, r := range results {
		if r.GetText() == str {
			return true
		}
	}
	return false
}

// findResult returns the result whose text matches, failing the test if absent.
func findResult(t *testing.T, results []*gozxing.Result, text string) *gozxing.Result {
	t.Helper()
	for _, r := range results {
		if r.GetText() == text {
			return r
		}
	}
	t.Fatalf("results do not contain %q; got %v", text, resultTexts(results))
	return nil
}

func resultTexts(results []*gozxing.Result) []string {
	texts := make([]string, len(results))
	for i, r := range results {
		texts[i] = r.GetText()
	}
	return texts
}

// newSAFragment builds a structured-append fragment. position is the 0-based
// symbol number, total is the number of symbols in the message.
func newSAFragment(t *testing.T, text string, raw []byte, position, total, parity int) *gozxing.Result {
	t.Helper()
	result := gozxing.NewResult(text, raw, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	if position < 0 || position > 15 || total < 1 || total > 16 || position >= total {
		t.Fatalf("invalid structured-append position=%d total=%d", position, total)
	}
	result.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE,
		(position<<4)+(total-1))
	result.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_PARITY, parity)
	result.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, "L")
	return result
}

func TestProcessStructuredAppend(t *testing.T) {
	sa1 := gozxing.NewResult("SA1", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	sa2 := gozxing.NewResult("SA2", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	sa3 := gozxing.NewResult("SA3", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	nsa := gozxing.NewResult("NotSA", []byte{}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	sa1.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, "L")
	sa2.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, "L")
	sa3.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, "L")
	nsa.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, "L")

	expectedByteSegments := [][]byte{[]byte("ByteSegment")}
	sa2.PutMetadata(gozxing.ResultMetadataType_BYTE_SEGMENTS, expectedByteSegments)
	nsa.PutMetadata(gozxing.ResultMetadataType_BYTE_SEGMENTS, expectedByteSegments)

	// no structured append
	results := processStructuredAppend([]*gozxing.Result{sa3, sa1, nsa, sa2})
	if len(results) != 4 {
		t.Fatalf("processed results count=%v, wants %v", len(results), 4)
	}
	for _, str := range []string{"SA1", "SA2", "SA3", "NotSA"} {
		if !resultsContains(results, str) {
			t.Fatalf("results dose not contain \"%s\"", str)
		}
	}

	// with structured append: three fragments of one message (parity 1).
	sa1.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (0<<4)+2)
	sa2.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (1<<4)+2)
	sa3.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (2<<4)+2)
	for _, r := range []*gozxing.Result{sa1, sa2, sa3} {
		r.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_PARITY, 1)
	}
	results = processStructuredAppend([]*gozxing.Result{sa3, sa1, nsa, sa2})
	if len(results) != 2 {
		t.Fatalf("processed results count=%v, wants %v", len(results), 2)
	}
	for _, str := range []string{"SA1SA2SA3", "NotSA"} {
		if !resultsContains(results, str) {
			t.Fatalf("results dose not contain \"%s\"", str)
		}
	}

	for _, r := range results {
		byteSetments, ok := r.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte)
		if !ok {
			t.Fatalf("result(%v) must have BYTE_SEGMENTS metadata", r)
		}
		if !reflect.DeepEqual(byteSetments, expectedByteSegments) {
			t.Fatalf("result(%v) byteSegments = %v, want %v", r, byteSetments, expectedByteSegments)
		}
	}
}

// TestProcessStructuredAppend_TwoGroupsInterleaved verifies that two distinct
// structured-append messages scanned in one image are grouped separately: each
// must produce exactly one correctly concatenated result, regardless of how the
// fragments are interleaved in the input.
func TestProcessStructuredAppend_TwoGroupsInterleaved(t *testing.T) {
	// Group A: two fragments, parity identifier 5.
	a0 := newSAFragment(t, "AAA-1", []byte{0x01, 0x02}, 0, 2, 5)
	a1 := newSAFragment(t, "AAA-2", []byte{0x03, 0x04}, 1, 2, 5)
	// Group B: two fragments, different parity identifier 9.
	b0 := newSAFragment(t, "BBB-1", []byte{0x11, 0x12}, 0, 2, 9)
	b1 := newSAFragment(t, "BBB-2", []byte{0x13, 0x14}, 1, 2, 9)
	plain := gozxing.NewResult("plain", []byte{0x21}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)

	// Fixed interleaved input: A0, B0, A1, B1 plus an unrelated code.
	input := []*gozxing.Result{a0, b0, plain, a1, b1}
	results := processStructuredAppend(input)

	if got, want := len(results), 3; got != want {
		t.Fatalf("len(results) = %v, wants %v (texts=%v)", got, want, resultTexts(results))
	}

	aMerged := findResult(t, results, "AAA-1AAA-2")
	bMerged := findResult(t, results, "BBB-1BBB-2")
	if !resultsContains(results, "plain") {
		t.Fatalf("non-structured-append result lost: %v", resultTexts(results))
	}

	// Raw bytes must be concatenated in symbol order, not input order.
	if got, want := aMerged.GetRawBytes(), []byte{0x01, 0x02, 0x03, 0x04}; !reflect.DeepEqual(got, want) {
		t.Fatalf("group A rawBytes = %v, wants %v", got, want)
	}
	if got, want := bMerged.GetRawBytes(), []byte{0x11, 0x12, 0x13, 0x14}; !reflect.DeepEqual(got, want) {
		t.Fatalf("group B rawBytes = %v, wants %v", got, want)
	}

	// A merged result carries no fragment-level structured-append sequence.
	for _, r := range []*gozxing.Result{aMerged, bMerged} {
		if _, ok := r.GetResultMetadata()[gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE]; ok {
			t.Fatalf("merged result must drop STRUCTURED_APPEND_SEQUENCE: %v", r.GetResultMetadata())
		}
		if got, ok := r.GetResultMetadata()[gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL].(string); !ok || got != "L" {
			t.Fatalf("merged result must retain common EC level, got %v", r.GetResultMetadata())
		}
	}

	// Input order independence: every permutation yields the same set of texts.
	expectedTexts := map[string]bool{"AAA-1AAA-2": true, "BBB-1BBB-2": true, "plain": true}
	permutations := [][]*gozxing.Result{
		{b1, a1, b0, a0, plain},
		{plain, b0, b1, a0, a1},
		{a1, a0, b1, b0, plain},
		{b0, a0, b1, a1, plain},
	}
	for pi, perm := range permutations {
		got := processStructuredAppend(perm)
		if len(got) != 3 {
			t.Fatalf("permutation %d: len=%d, wants 3 (%v)", pi, len(got), resultTexts(got))
		}
		for _, r := range got {
			if !expectedTexts[r.GetText()] {
				t.Fatalf("permutation %d: unexpected text %q in %v", pi, r.GetText(), resultTexts(got))
			}
		}
	}
}

// TestProcessStructuredAppend_MissingFragment ensures an incomplete group is
// never silently concatenated: each fragment is returned with its own content.
func TestProcessStructuredAppend_MissingFragment(t *testing.T) {
	// Message declares 3 symbols, but only positions 0 and 2 were scanned.
	s0 := newSAFragment(t, "part0", []byte{0x0a}, 0, 3, 7)
	s2 := newSAFragment(t, "part2", []byte{0x0c}, 2, 3, 7)

	results := processStructuredAppend([]*gozxing.Result{s2, s0})
	if got, want := len(results), 2; got != want {
		t.Fatalf("len(results) = %v, wants %v (%v)", got, want, resultTexts(results))
	}
	if !resultsContains(results, "part0") || !resultsContains(results, "part2") {
		t.Fatalf("incomplete fragments must be kept individually, got %v", resultTexts(results))
	}
	for _, r := range results {
		// Fragment-level metadata and raw bytes stay intact.
		if _, ok := r.GetResultMetadata()[gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE]; !ok {
			t.Fatalf("fragment must retain its sequence metadata: %v", r.GetResultMetadata())
		}
		if len(r.GetRawBytes()) != 1 {
			t.Fatalf("fragment raw bytes must be preserved, got %v", r.GetRawBytes())
		}
	}
}

// TestProcessStructuredAppend_DuplicateSequence ensures conflicting sequence
// numbers prevent any merging, even when the number of fragments matches.
func TestProcessStructuredAppend_DuplicateSequence(t *testing.T) {
	// Three fragments expected, but two different symbols both claim position 0.
	d1 := newSAFragment(t, "dup0-a", []byte{0x01}, 0, 3, 3)
	d2 := newSAFragment(t, "dup0-b", []byte{0x02}, 0, 3, 3)
	d3 := newSAFragment(t, "pos1", []byte{0x03}, 1, 3, 3)

	results := processStructuredAppend([]*gozxing.Result{d3, d1, d2})
	if got, want := len(results), 3; got != want {
		t.Fatalf("len(results) = %v, wants %v (%v)", got, want, resultTexts(results))
	}
	for _, want := range []string{"dup0-a", "dup0-b", "pos1"} {
		if !resultsContains(results, want) {
			t.Fatalf("conflicting fragments must remain unmerged; missing %q in %v", want, resultTexts(results))
		}
	}
}

// TestProcessStructuredAppend_AnomalousMetadata ensures fragments with missing
// or inconsistent structured-append metadata are never merged.
func TestProcessStructuredAppend_AnomalousMetadata(t *testing.T) {
	// Same position/total shape as a valid 2-symbol group, but no parity key.
	noParity0 := gozxing.NewResult("np0", []byte{0x01}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	noParity1 := gozxing.NewResult("np1", []byte{0x02}, []gozxing.ResultPoint{}, gozxing.BarcodeFormat_QR_CODE)
	noParity0.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (0<<4)+1)
	noParity1.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE, (1<<4)+1)

	results := processStructuredAppend([]*gozxing.Result{noParity1, noParity0})
	if got, want := len(results), 2; got != want {
		t.Fatalf("len(results) = %v, wants %v (%v)", got, want, resultTexts(results))
	}
	if !resultsContains(results, "np0") || !resultsContains(results, "np1") {
		t.Fatalf("fragments without parity must not merge, got %v", resultTexts(results))
	}

	// Same parity but disagreeing total counts cannot belong to one message.
	mismatchA := newSAFragment(t, "mmA", []byte{0x03}, 0, 2, 4)
	mismatchB := newSAFragment(t, "mmB", []byte{0x04}, 0, 3, 4)
	results = processStructuredAppend([]*gozxing.Result{mismatchB, mismatchA})
	if got, want := len(results), 2; got != want {
		t.Fatalf("len(results) = %v, wants %v (%v)", got, want, resultTexts(results))
	}
	if !resultsContains(results, "mmA") || !resultsContains(results, "mmB") {
		t.Fatalf("fragments with mismatched totals must not merge, got %v", resultTexts(results))
	}
}

func TestQRCodeMultiReader_DecodeMultiple(t *testing.T) {
	reader := NewQRCodeMultiReader()

	bmp, _ := gozxing.NewBitMatrix(1, 1)
	img := testutil.NewBinaryBitmapFromBitMatrix(bmp)
	_, e := reader.DecodeMultiple(img, nil)
	if _, ok := e.(gozxing.NotFoundException); !ok {
		t.Fatalf("DecodeMultiple must be NotFoundException, %T", e)
	}

	bmp, _ = gozxing.NewBitMatrix(10, 10)
	img = testutil.NewBinaryBitmapFromBitMatrix(bmp)
	_, e = reader.DecodeMultiple(img, nil)
	if _, ok := e.(gozxing.NotFoundException); !ok {
		t.Fatalf("DecodeMultiple must be NotFoundException, %T", e)
	}

	bmp, _ = gozxing.ParseStringToBitMatrix(qrstr, "##", "  ")
	img = testutil.NewBinaryBitmapFromBitMatrix(bmp)
	results, e := reader.DecodeMultiple(img, nil)
	if e != nil {
		t.Fatalf("DecodeMultiple returns error: %v", e)
	}
	if n := len(results); n != 2 {
		t.Fatalf("DecodeMultiple len(results) = %v, wants 2", n)
	}
	for i, r := range results {
		if r.GetText() != "hello\n" {
			t.Fatalf("DecodeMultiple results[%v] = \"%v\", wants \"hello\\n\"", i, r.GetText())
		}
	}

	bmp, _ = gozxing.ParseStringToBitMatrix(qrstr, "##", "  ")
	bmp = testutil.MirrorBitMatrix(bmp)
	img = testutil.NewBinaryBitmapFromBitMatrix(bmp)
	results, e = reader.DecodeMultiple(img, nil)
	if e != nil {
		t.Fatalf("DecodeMultiple returns error: %v", e)
	}
	if n := len(results); n != 2 {
		t.Fatalf("DecodeMultiple len(results) = %v, wants 2", n)
	}
	for i, r := range results {
		if r.GetText() != "hello\n" {
			t.Fatalf("DecodeMultiple results[%v] = \"%v\", wants \"hello\\n\"", i, r.GetText())
		}
	}

	bmp, _ = gozxing.ParseStringToBitMatrix(qrstr, "##", "  ")
	bmp.SetRegion(8, 8, 10, 10)
	img = testutil.NewBinaryBitmapFromBitMatrix(bmp)
	results, e = reader.DecodeMultiple(img, nil)
	if e != nil {
		t.Fatalf("DecodeMultiple returns error: %v", e)
	}
	if n := len(results); n != 1 {
		t.Fatalf("DecodeMultiple len(results) = %v, wants 1", n)
	}
	if txt := results[0].GetText(); txt != "hello\n" {
		t.Fatalf("DecodeMultiple results[0] = \"%v\", wants \"hello\\n\"", txt)
	}
}

func TestQRCodeMultiReader_DecodeMultipleWithoutHint(t *testing.T) {
	reader := NewQRCodeMultiReader()

	testResults := []struct {
		file     string
		contents []string
	}{
		// https://github.com/zxing/zxing/tree/master/core/src/test/resources/blackbox/multi-qrcode-1
		{"testdata/1.png", []string{
			"You get to CREATE OUR JOURNAL PROMPT FOR THE DAY!  Yay!  Way to go!  ",
			"You earned the class 5 EXTRA MINUTES OF RECESS!!  Fabulous!!  Way to go!!",
			"You earned the class a 5 MINUTE DANCE PARTY!!  Awesome!  Way to go!  Let's boogie!",
			"You get to SIT AT MRS. SIGMON'S DESK FOR A DAY!!  Awesome!!  Way to go!! Guess I better clean up! :)",
		}},
		// ISO/IEC 18004:2000 Figure 22
		{"testdata/sa.png", []string{
			"ABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789ABCDEFGHIJKLMNOPQRSTUVWXYZ",
		}},
	}
	for _, test := range testResults {
		bmp := testutil.NewBinaryBitmapFromFile(test.file)
		results, e := reader.DecodeMultipleWithoutHint(bmp)
		if e != nil {
			t.Fatalf("DecodeMultiple returns error: %v", e)
		}
		if nr, ne := len(results), len(test.contents); nr != ne {
			t.Fatalf("len(results) = %v, wants %v", nr, ne)
		}
		for i, r := range results {
			if txt, expect := r.GetText(), test.contents[i]; txt != expect {
				t.Fatalf("results[%v] = \n\"%v\", wants \n\"%v\"", i, txt, expect)
			}
		}
	}
}
