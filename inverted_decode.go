package gozxing

// DecodeWithInversionFallback runs decode once on the given image. If that fails with a
// ReaderException (a barcode reading failure such as NotFoundException, ChecksumException or
// FormatException) and the DecodeHintType_ALSO_INVERTED hint is set, it retries the decode on an
// inverted copy of the image. The passed-in image is never modified.
//
// Errors that are not ReaderException (e.g. an illegal argument) are returned immediately without
// an inverted retry, so they are not masked. When the inverted retry also fails, the error from
// the first attempt is returned.
func DecodeWithInversionFallback(
	image *BinaryBitmap,
	hints map[DecodeHintType]interface{},
	decode func(*BinaryBitmap, map[DecodeHintType]interface{}) (*Result, error),
) (*Result, error) {
	result, e := decode(image, hints)
	if e == nil {
		return result, nil
	}
	if _, ok := e.(ReaderException); !ok {
		return nil, e
	}
	if _, ok := hints[DecodeHintType_ALSO_INVERTED]; !ok {
		return nil, e
	}

	invertedImage, err := image.Invert()
	if err != nil {
		// Building the inverted image failed for a reason unrelated to barcode reading;
		// surface that rather than pretending the barcode was not found.
		return nil, err
	}
	invertedResult, invertedErr := decode(invertedImage, hints)
	if invertedErr != nil {
		// Both attempts failed: keep the error from the original attempt.
		return nil, e
	}
	return invertedResult, nil
}
