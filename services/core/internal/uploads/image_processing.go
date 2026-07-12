package uploads

import (
	"bytes"
	"crypto/sha256"
	"encoding/binary"
	"encoding/hex"
	"errors"
	"image"
	"image/jpeg"
	"image/png"
	"io"

	"github.com/zapna/core/internal/safecast"
	xdraw "golang.org/x/image/draw"
	"golang.org/x/image/webp"
)

var errImageProcessingInvalid = errors.New("upload image is invalid")

type ProcessedImageVariant struct {
	Name         VariantName
	WidthPixels  int
	HeightPixels int
	ContentType  string
	SHA256       string
	Body         []byte
}

type ProcessedImageResult struct {
	SourceWidthPixels  int
	SourceHeightPixels int
	Variants           []ProcessedImageVariant
}

// NormalizeProductImage is the single metadata-removal boundary for product
// images. It bounds and validates dimensions before decoding, applies only the
// allowlisted EXIF orientation value, and re-encodes pixels without carrying
// any source metadata forward.
func NormalizeProductImage(source io.Reader, contentType string) (ProcessedImageResult, error) {
	if source == nil {
		return ProcessedImageResult{}, errImageProcessingInvalid
	}
	body, err := io.ReadAll(io.LimitReader(source, MaxProductImageBytes+1))
	if err != nil || int64(len(body)) > MaxProductImageBytes {
		return ProcessedImageResult{}, errImageProcessingInvalid
	}

	config, err := decodeImageConfig(body, contentType)
	if err != nil {
		return ProcessedImageResult{}, errImageProcessingInvalid
	}
	if result := ValidateImageDimensions(config.Width, config.Height); !result.OK() {
		return ProcessedImageResult{}, errImageProcessingInvalid
	}

	orientation := uint16(1)
	if contentType == MIMEImageJPEG {
		orientation, err = jpegEXIFOrientation(body)
		if err != nil {
			return ProcessedImageResult{}, errImageProcessingInvalid
		}
	}
	decoded, err := decodeImage(body, contentType)
	if err != nil {
		return ProcessedImageResult{}, errImageProcessingInvalid
	}
	oriented := applyImageOrientation(decoded, orientation)
	width, height := oriented.Bounds().Dx(), oriented.Bounds().Dy()
	if result := ValidateImageDimensions(width, height); !result.OK() {
		return ProcessedImageResult{}, errImageProcessingInvalid
	}

	hasAlpha := !imageOpaque(oriented)
	result := ProcessedImageResult{
		SourceWidthPixels:  width,
		SourceHeightPixels: height,
		Variants:           make([]ProcessedImageVariant, 0, len(ImageVariantSpecs())),
	}
	for _, spec := range ImageVariantSpecs() {
		plan, validation := PlanImageVariant(width, height, spec.Name, hasAlpha)
		if !validation.OK() {
			return ProcessedImageResult{}, errImageProcessingInvalid
		}
		resized := image.NewNRGBA(image.Rect(0, 0, plan.Width, plan.Height))
		xdraw.CatmullRom.Scale(resized, resized.Bounds(), oriented, oriented.Bounds(), xdraw.Over, nil)
		encoded, err := encodeNormalizedImage(resized, plan)
		if err != nil {
			return ProcessedImageResult{}, errImageProcessingInvalid
		}
		digest := sha256.Sum256(encoded)
		result.Variants = append(result.Variants, ProcessedImageVariant{
			Name:         plan.Name,
			WidthPixels:  plan.Width,
			HeightPixels: plan.Height,
			ContentType:  plan.ContentType,
			SHA256:       hex.EncodeToString(digest[:]),
			Body:         encoded,
		})
	}
	return result, nil
}

func decodeImageConfig(body []byte, contentType string) (image.Config, error) {
	reader := bytes.NewReader(body)
	switch contentType {
	case MIMEImageJPEG:
		return jpeg.DecodeConfig(reader)
	case MIMEImagePNG:
		return png.DecodeConfig(reader)
	case MIMEImageWebP:
		return webp.DecodeConfig(reader)
	default:
		return image.Config{}, errImageProcessingInvalid
	}
}

func decodeImage(body []byte, contentType string) (image.Image, error) {
	reader := bytes.NewReader(body)
	switch contentType {
	case MIMEImageJPEG:
		return jpeg.Decode(reader)
	case MIMEImagePNG:
		return png.Decode(reader)
	case MIMEImageWebP:
		return webp.Decode(reader)
	default:
		return nil, errImageProcessingInvalid
	}
}

func encodeNormalizedImage(source image.Image, plan ImageVariantPlan) ([]byte, error) {
	var output bytes.Buffer
	var err error
	switch plan.ContentType {
	case MIMEImagePNG:
		encoder := png.Encoder{CompressionLevel: png.DefaultCompression}
		err = encoder.Encode(&output, source)
	case MIMEImageJPEG:
		err = jpeg.Encode(&output, source, &jpeg.Options{Quality: plan.JPEGQuality})
	default:
		err = errImageProcessingInvalid
	}
	if err != nil {
		return nil, err
	}
	return output.Bytes(), nil
}

func imageOpaque(source image.Image) bool {
	if opaque, ok := source.(interface{ Opaque() bool }); ok {
		return opaque.Opaque()
	}
	bounds := source.Bounds()
	for y := bounds.Min.Y; y < bounds.Max.Y; y++ {
		for x := bounds.Min.X; x < bounds.Max.X; x++ {
			_, _, _, alpha := source.At(x, y).RGBA()
			if alpha != 0xffff {
				return false
			}
		}
	}
	return true
}

func applyImageOrientation(source image.Image, orientation uint16) image.Image {
	bounds := source.Bounds()
	width, height := bounds.Dx(), bounds.Dy()
	outputWidth, outputHeight := width, height
	if orientation >= 5 && orientation <= 8 {
		outputWidth, outputHeight = height, width
	}
	output := image.NewNRGBA(image.Rect(0, 0, outputWidth, outputHeight))
	for y := 0; y < height; y++ {
		for x := 0; x < width; x++ {
			destinationX, destinationY := orientedCoordinate(x, y, width, height, orientation)
			output.Set(destinationX, destinationY, source.At(bounds.Min.X+x, bounds.Min.Y+y))
		}
	}
	return output
}

func orientedCoordinate(x, y, width, height int, orientation uint16) (int, int) {
	switch orientation {
	case 2:
		return width - 1 - x, y
	case 3:
		return width - 1 - x, height - 1 - y
	case 4:
		return x, height - 1 - y
	case 5:
		return y, x
	case 6:
		return height - 1 - y, x
	case 7:
		return height - 1 - y, width - 1 - x
	case 8:
		return y, width - 1 - x
	default:
		return x, y
	}
}

// jpegEXIFOrientation reads only APP1's bounded TIFF orientation entry. All
// other EXIF bytes are ignored and the subsequent re-encode drops them.
func jpegEXIFOrientation(body []byte) (uint16, error) {
	if len(body) < 4 || body[0] != 0xff || body[1] != 0xd8 {
		return 0, errImageProcessingInvalid
	}
	for offset := 2; offset+4 <= len(body); {
		if body[offset] != 0xff {
			return 0, errImageProcessingInvalid
		}
		for offset < len(body) && body[offset] == 0xff {
			offset++
		}
		if offset >= len(body) {
			return 0, errImageProcessingInvalid
		}
		marker := body[offset]
		offset++
		if marker == 0xda || marker == 0xd9 {
			break
		}
		if marker == 0x01 || marker >= 0xd0 && marker <= 0xd7 {
			continue
		}
		if offset+2 > len(body) {
			return 0, errImageProcessingInvalid
		}
		segmentLength := int(binary.BigEndian.Uint16(body[offset : offset+2]))
		if segmentLength < 2 || offset+segmentLength > len(body) {
			return 0, errImageProcessingInvalid
		}
		payload := body[offset+2 : offset+segmentLength]
		if marker == 0xe1 && len(payload) >= 6 && bytes.Equal(payload[:6], []byte("Exif\x00\x00")) {
			return tiffOrientation(payload[6:])
		}
		offset += segmentLength
	}
	return 1, nil
}

func tiffOrientation(tiff []byte) (uint16, error) {
	if len(tiff) < 8 {
		return 0, errImageProcessingInvalid
	}
	var order binary.ByteOrder
	switch string(tiff[:2]) {
	case "II":
		order = binary.LittleEndian
	case "MM":
		order = binary.BigEndian
	default:
		return 0, errImageProcessingInvalid
	}
	if order.Uint16(tiff[2:4]) != 42 {
		return 0, errImageProcessingInvalid
	}
	ifdOffset := uint64(order.Uint32(tiff[4:8]))
	maximumOffset, err := safecast.FromInt[uint64](len(tiff) - 2)
	if err != nil || ifdOffset > maximumOffset {
		return 0, errImageProcessingInvalid
	}
	count := uint64(order.Uint16(tiff[ifdOffset : ifdOffset+2]))
	entriesStart := ifdOffset + 2
	if count > 1024 || entriesStart+count*12 > uint64(len(tiff)) {
		return 0, errImageProcessingInvalid
	}
	for index := uint64(0); index < count; index++ {
		entry := tiff[entriesStart+index*12 : entriesStart+(index+1)*12]
		if order.Uint16(entry[:2]) != 0x0112 {
			continue
		}
		if order.Uint16(entry[2:4]) != 3 || order.Uint32(entry[4:8]) != 1 {
			return 0, errImageProcessingInvalid
		}
		orientation := order.Uint16(entry[8:10])
		if orientation < 1 || orientation > 8 {
			return 0, errImageProcessingInvalid
		}
		return orientation, nil
	}
	return 1, nil
}
