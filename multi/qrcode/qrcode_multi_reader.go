package qrcode

import (
	"bytes"
	"sort"

	"github.com/makiuchi-d/gozxing"
	"github.com/makiuchi-d/gozxing/multi"
	"github.com/makiuchi-d/gozxing/multi/qrcode/detector"
	"github.com/makiuchi-d/gozxing/qrcode"
	"github.com/makiuchi-d/gozxing/qrcode/decoder"
)

// This implementation can detect and decode multiple QR Codes in an image.

var (
	noPoints = []gozxing.ResultPoint{}
)

type QRCodeMultiReader struct {
	*qrcode.QRCodeReader
}

func NewQRCodeMultiReader() multi.MultipleBarcodeReader {
	return &QRCodeMultiReader{
		qrcode.NewQRCodeReader().(*qrcode.QRCodeReader),
	}
}

func (this *QRCodeMultiReader) DecodeMultipleWithoutHint(image *gozxing.BinaryBitmap) ([]*gozxing.Result, error) {
	return this.DecodeMultiple(image, nil)
}

func (this *QRCodeMultiReader) DecodeMultiple(image *gozxing.BinaryBitmap, hints map[gozxing.DecodeHintType]interface{}) ([]*gozxing.Result, error) {
	results := make([]*gozxing.Result, 0)
	matrix, e := image.GetBlackMatrix()
	if e != nil {
		return results, e
	}
	detectorResults, e := detector.NewMultiDetector(matrix).DetectMulti(hints)
	if e != nil {
		return results, e
	}
	for _, detectorResult := range detectorResults {
		decoderResult, e := this.GetDecoder().Decode(detectorResult.GetBits(), hints)
		if e != nil {
			if _, ok := e.(gozxing.ReaderException); ok {
				// ignore and continue
				continue
			} else {
				return results, e
			}
		}
		points := detectorResult.GetPoints()
		// If the code was mirrored: swap the bottom-left and the top-right points.
		if metadata, ok := decoderResult.GetOther().(*decoder.QRCodeDecoderMetaData); ok {
			metadata.ApplyMirroredCorrection(points)
		}
		result := gozxing.NewResult(decoderResult.GetText(), decoderResult.GetRawBytes(), points,
			gozxing.BarcodeFormat_QR_CODE)
		byteSegments := decoderResult.GetByteSegments()
		if byteSegments != nil {
			result.PutMetadata(gozxing.ResultMetadataType_BYTE_SEGMENTS, byteSegments)
		}
		ecLevel := decoderResult.GetECLevel()
		if ecLevel != "" {
			result.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, ecLevel)
		}
		if decoderResult.HasStructuredAppend() {
			result.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE,
				decoderResult.GetStructuredAppendSequenceNumber())
			result.PutMetadata(gozxing.ResultMetadataType_STRUCTURED_APPEND_PARITY,
				decoderResult.GetStructuredAppendParity())
		}
		results = append(results, result)
	}
	if len(results) != 0 {
		results = processStructuredAppend(results)
	}
	return results, nil
}

// saGroupKey identifies one structured-append message.
//
// Every symbol belonging to the same structured-append message carries the
// same parity byte and the same total number of symbols (encoded in the low
// nibble of the sequence byte). Two messages scanned in the same image are
// therefore distinguishable by this pair, even when their symbol sequence
// numbers overlap.
type saGroupKey struct {
	parity     int
	totalCount int
}

// parseSA extracts the structured-append metadata of a result.
//
// The sequence byte packs the 0-based symbol position in its high nibble and
// (total number of symbols - 1) in its low nibble. ok is false when the
// structured-append metadata is absent or carries an unexpected type, so that
// such a result can never be silently merged into a message.
func parseSA(result *gozxing.Result) (position, totalCount, parity int, ok bool) {
	metadata := result.GetResultMetadata()
	seqValue, seqOK := metadata[gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE].(int)
	parityValue, parityOK := metadata[gozxing.ResultMetadataType_STRUCTURED_APPEND_PARITY].(int)
	if !seqOK || !parityOK {
		return 0, 0, 0, false
	}
	position = (seqValue >> 4) & 0x0F
	totalCount = (seqValue & 0x0F) + 1
	return position, totalCount, parityValue, true
}

// processStructuredAppend merges the symbols of structured-append QR codes.
//
// Symbols are grouped by their structured-append identifier (parity and total
// symbol count). A group is concatenated into a single result only when it is
// complete and conflict-free: every position from 0 to totalCount-1 must be
// present exactly once and the metadata of every fragment must be consistent.
// Groups with missing fragments, duplicate sequence numbers or anomalous
// metadata are left untouched instead of being silently concatenated, as are
// results which are not part of any structured-append message.
func processStructuredAppend(results []*gozxing.Result) []*gozxing.Result {
	standalone := make([]*gozxing.Result, 0)
	groups := make(map[saGroupKey][]*gozxing.Result)
	hasSA := false

	// Split non-structured-append results from the SA fragments and group the
	// fragments by their structured-append identifier.
	for _, result := range results {
		_, totalCount, parity, ok := parseSA(result)
		if !ok {
			// Ordinary code, or malformed structured-append metadata: never a
			// candidate for merging.
			standalone = append(standalone, result)
			continue
		}
		hasSA = true
		key := saGroupKey{parity: parity, totalCount: totalCount}
		groups[key] = append(groups[key], result)
	}
	if !hasSA {
		return results
	}

	// Visit groups in a deterministic order so that the output does not depend
	// on the order in which the symbols were detected.
	keys := make([]saGroupKey, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].parity != keys[j].parity {
			return keys[i].parity < keys[j].parity
		}
		return keys[i].totalCount < keys[j].totalCount
	})

	newResults := append(make([]*gozxing.Result, 0, len(results)), standalone...)
	for _, key := range keys {
		fragments := groups[key]
		if merged, ok := mergeSASymbolGroup(fragments, key); ok {
			newResults = append(newResults, merged)
		} else {
			// Incomplete or conflicting group: keep every fragment as its own
			// result, preserving its text, raw bytes and metadata. Deterministic
			// ordering keeps the output independent of detection order.
			sort.Slice(fragments, fragmentOrdering(fragments))
			newResults = append(newResults, fragments...)
		}
	}
	return newResults
}

// mergeSASymbolGroup concatenates one validated structured-append group.
// It returns ok=false when the group must not be merged.
func mergeSASymbolGroup(fragments []*gozxing.Result, key saGroupKey) (*gozxing.Result, bool) {
	totalCount := key.totalCount

	// There must be exactly as many fragments as the message declares.
	if len(fragments) != totalCount {
		return nil, false
	}

	// Every symbol position 0..totalCount-1 must appear exactly once.
	seen := make([]bool, totalCount)
	for _, fragment := range fragments {
		position, fragmentTotal, fragmentParity, ok := parseSA(fragment)
		if !ok ||
			fragmentTotal != totalCount || fragmentParity != key.parity ||
			position < 0 || position >= totalCount || seen[position] {
			// Anomalous metadata, out-of-range or duplicate sequence number.
			return nil, false
		}
		seen[position] = true
	}

	// Order the fragments by sequence number before concatenating.
	ordered := append(make([]*gozxing.Result, 0, len(fragments)), fragments...)
	sort.Slice(ordered, newSAComparator(ordered))

	concatedText := make([]byte, 0)
	rawBytesLen := 0
	byteSegmentLength := 0
	for _, fragment := range ordered {
		concatedText = append(concatedText, []byte(fragment.GetText())...)
		rawBytesLen += len(fragment.GetRawBytes())
		if byteSegments, ok := fragment.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte); ok {
			for _, segment := range byteSegments {
				byteSegmentLength += len(segment)
			}
		}
	}

	newRawBytes := make([]byte, rawBytesLen)
	newByteSegment := make([]byte, byteSegmentLength)
	rawBytesIndex := 0
	byteSegmentIndex := 0
	for _, fragment := range ordered {
		copy(newRawBytes[rawBytesIndex:], fragment.GetRawBytes())
		rawBytesIndex += len(fragment.GetRawBytes())

		if byteSegments, ok := fragment.GetResultMetadata()[gozxing.ResultMetadataType_BYTE_SEGMENTS].([][]byte); ok {
			for _, segment := range byteSegments {
				copy(newByteSegment[byteSegmentIndex:], segment)
				byteSegmentIndex += len(segment)
			}
		}
	}

	merged := gozxing.NewResult(string(concatedText), newRawBytes, noPoints, gozxing.BarcodeFormat_QR_CODE)
	if byteSegmentLength > 0 {
		merged.PutMetadata(gozxing.ResultMetadataType_BYTE_SEGMENTS, [][]byte{newByteSegment})
	}
	// Keep the error correction level only when every fragment agrees on it.
	if ecLevel, ok := commonECLevel(ordered); ok {
		merged.PutMetadata(gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL, ecLevel)
	}
	return merged, true
}

// commonECLevel returns the shared error correction level of the fragments,
// or ok=false when it is absent or fragments disagree.
func commonECLevel(fragments []*gozxing.Result) (string, bool) {
	ecLevel := ""
	for i, fragment := range fragments {
		ec, _ := fragment.GetResultMetadata()[gozxing.ResultMetadataType_ERROR_CORRECTION_LEVEL].(string)
		if i == 0 {
			ecLevel = ec
		} else if ec != ecLevel {
			return "", false
		}
	}
	return ecLevel, ecLevel != ""
}

// fragmentOrdering orders fragments of an invalid group deterministically: by
// symbol position, then text and raw bytes as tie-breakers for duplicates.
func fragmentOrdering(fragments []*gozxing.Result) func(int, int) bool {
	return func(i, j int) bool {
		pi, _, _, _ := parseSA(fragments[i])
		pj, _, _, _ := parseSA(fragments[j])
		if pi != pj {
			return pi < pj
		}
		if ti, tj := fragments[i].GetText(), fragments[j].GetText(); ti != tj {
			return ti < tj
		}
		return bytes.Compare(fragments[i].GetRawBytes(), fragments[j].GetRawBytes()) < 0
	}
}

func newSAComparator(results []*gozxing.Result) func(int, int) bool {
	return func(a, b int) bool {
		aNumber, _ := results[a].GetResultMetadata()[gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE].(int)
		bNumber, _ := results[b].GetResultMetadata()[gozxing.ResultMetadataType_STRUCTURED_APPEND_SEQUENCE].(int)
		return aNumber < bNumber
	}
}
