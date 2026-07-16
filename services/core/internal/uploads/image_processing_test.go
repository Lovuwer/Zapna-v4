package uploads

import (
	"bytes"
	"encoding/base64"
	"encoding/binary"
	"image"
	"image/color"
	"image/jpeg"
	"image/png"
	"strings"
	"testing"
)

func TestImageProcessingCreatesExactBoundedMetadataFreeVariants(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2000, 1000))
	for y := 0; y < 1000; y++ {
		for x := 0; x < 2000; x++ {
			source.SetNRGBA(x, y, color.NRGBA{R: uint8(x), G: uint8(y), B: 73, A: 255})
		}
	}
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, source, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	body := insertJPEGEXIFOrientation(t, encoded.Bytes(), 1, "GPSLatitude DEVICE-SERIAL private-camera")
	first, err := NormalizeProductImage(bytes.NewReader(body), MIMEImageJPEG)
	if err != nil {
		t.Fatal(err)
	}
	second, err := NormalizeProductImage(bytes.NewReader(body), MIMEImageJPEG)
	if err != nil {
		t.Fatal(err)
	}
	want := map[VariantName]image.Point{
		VariantThumbnail: {X: 256, Y: 128},
		VariantListing:   {X: 800, Y: 400},
		VariantDetail:    {X: 1600, Y: 800},
	}
	if len(first.Variants) != 3 || len(second.Variants) != 3 {
		t.Fatalf("variant counts = %d/%d", len(first.Variants), len(second.Variants))
	}
	for index, variant := range first.Variants {
		dimensions, ok := want[variant.Name]
		if !ok || variant.WidthPixels != dimensions.X || variant.HeightPixels != dimensions.Y || variant.ContentType != MIMEImageJPEG || len(variant.SHA256) != 64 {
			t.Fatalf("variant = %#v", variant)
		}
		for _, secret := range []string{"Exif", "GPSLatitude", "DEVICE-SERIAL", "private-camera"} {
			if bytes.Contains(variant.Body, []byte(secret)) {
				t.Fatalf("variant %s retained metadata %q", variant.Name, secret)
			}
		}
		if variant.SHA256 != second.Variants[index].SHA256 || !bytes.Equal(variant.Body, second.Variants[index].Body) {
			t.Fatalf("retry changed deterministic variant %s", variant.Name)
		}
	}
}

func TestImageProcessingAppliesJPEGOrientationBeforeSizing(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 3))
	source.Set(0, 0, color.NRGBA{R: 255, A: 255})
	var encoded bytes.Buffer
	if err := jpeg.Encode(&encoded, source, &jpeg.Options{Quality: 90}); err != nil {
		t.Fatal(err)
	}
	body := insertJPEGEXIFOrientation(t, encoded.Bytes(), 6, "GPS private")
	result, err := NormalizeProductImage(bytes.NewReader(body), MIMEImageJPEG)
	if err != nil {
		t.Fatal(err)
	}
	if result.SourceWidthPixels != 3 || result.SourceHeightPixels != 2 {
		t.Fatalf("oriented source dimensions = %dx%d", result.SourceWidthPixels, result.SourceHeightPixels)
	}
	for _, variant := range result.Variants {
		if variant.WidthPixels != 3 || variant.HeightPixels != 2 {
			t.Fatalf("small source was upscaled: %#v", variant)
		}
	}
}

func TestImageProcessingPreservesAlphaAsMetadataFreePNG(t *testing.T) {
	source := image.NewNRGBA(image.Rect(0, 0, 2, 2))
	source.SetNRGBA(0, 0, color.NRGBA{R: 255, A: 64})
	var encoded bytes.Buffer
	if err := png.Encode(&encoded, source); err != nil {
		t.Fatal(err)
	}
	body := insertPNGTextChunk(t, encoded.Bytes(), "XML:com.adobe.xmp", "private-xmp-payload")
	result, err := NormalizeProductImage(bytes.NewReader(body), MIMEImagePNG)
	if err != nil {
		t.Fatal(err)
	}
	for _, variant := range result.Variants {
		if variant.ContentType != MIMEImagePNG || bytes.Contains(variant.Body, []byte("private-xmp-payload")) || bytes.Contains(variant.Body, []byte("XML:com.adobe.xmp")) {
			t.Fatalf("alpha variant retained metadata or wrong type: %#v", variant)
		}
	}
}

func TestImageProcessingAcceptsWebPAndRejectsMalformedOrPixelBombs(t *testing.T) {
	webpBody, err := base64.StdEncoding.DecodeString("UklGRiIAAABXRUJQVlA4IBYAAAAwAQCdASoBAAEADsD+JaQAA3AAAAAA")
	if err != nil {
		t.Fatal(err)
	}
	result, err := NormalizeProductImage(bytes.NewReader(webpBody), MIMEImageWebP)
	if err != nil || len(result.Variants) != 3 {
		t.Fatalf("WebP result=%#v error=%v", result, err)
	}

	pixelBomb := buildPNGConfigFixture(9000, 9000)
	for name, body := range map[string][]byte{
		"malformed":  []byte("not-an-image"),
		"pixel bomb": pixelBomb,
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := NormalizeProductImage(bytes.NewReader(body), MIMEImagePNG); err == nil || strings.Contains(err.Error(), "not-an-image") {
				t.Fatalf("unsafe image error = %v", err)
			}
		})
	}
}

func insertJPEGEXIFOrientation(t *testing.T, body []byte, orientation uint16, sentinel string) []byte {
	t.Helper()
	if len(body) < 2 || body[0] != 0xff || body[1] != 0xd8 {
		t.Fatal("JPEG fixture missing SOI")
	}
	var payload bytes.Buffer
	payload.WriteString("Exif\x00\x00")
	payload.WriteString("II")
	_ = binary.Write(&payload, binary.LittleEndian, uint16(42))
	_ = binary.Write(&payload, binary.LittleEndian, uint32(8))
	_ = binary.Write(&payload, binary.LittleEndian, uint16(1))
	_ = binary.Write(&payload, binary.LittleEndian, uint16(0x0112))
	_ = binary.Write(&payload, binary.LittleEndian, uint16(3))
	_ = binary.Write(&payload, binary.LittleEndian, uint32(1))
	_ = binary.Write(&payload, binary.LittleEndian, orientation)
	_ = binary.Write(&payload, binary.LittleEndian, uint16(0))
	_ = binary.Write(&payload, binary.LittleEndian, uint32(0))
	payload.WriteString(sentinel)
	if payload.Len()+2 > 0xffff {
		t.Fatal("EXIF fixture too large")
	}
	segment := []byte{0xff, 0xe1, byte((payload.Len() + 2) >> 8), byte(payload.Len() + 2)}
	segment = append(segment, payload.Bytes()...)
	result := append([]byte(nil), body[:2]...)
	result = append(result, segment...)
	return append(result, body[2:]...)
}

func insertPNGTextChunk(t *testing.T, body []byte, key string, value string) []byte {
	t.Helper()
	iend := bytes.LastIndex(body, []byte("IEND"))
	if iend < 4 {
		t.Fatal("PNG fixture missing IEND")
	}
	iend -= 4
	var chunk bytes.Buffer
	writePNGChunk(&chunk, "tEXt", append(append([]byte(key), 0), []byte(value)...))
	result := append([]byte(nil), body[:iend]...)
	result = append(result, chunk.Bytes()...)
	return append(result, body[iend:]...)
}

func buildPNGConfigFixture(width uint32, height uint32) []byte {
	var buffer bytes.Buffer
	buffer.Write([]byte{0x89, 'P', 'N', 'G', 0x0d, 0x0a, 0x1a, 0x0a})
	ihdr := make([]byte, 13)
	binary.BigEndian.PutUint32(ihdr[:4], width)
	binary.BigEndian.PutUint32(ihdr[4:8], height)
	ihdr[8] = 8
	ihdr[9] = 6
	writePNGChunk(&buffer, "IHDR", ihdr)
	writePNGChunk(&buffer, "IEND", nil)
	return buffer.Bytes()
}
