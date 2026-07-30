package uploadfixture

import (
	"crypto/sha256"
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrInvalidProductImage = errors.New("invalid product image fixture")

type ProductImageVariant struct {
	VariantID     string
	Name          string
	ContentSHA256 []byte
	Width         int32
	Height        int32
	SafePublicRef string
}

type ProductImage struct {
	UploadID            string
	DetectedContentType string
	FinalSizeBytes      int64
	ContentSHA256       []byte
	ReadyAt             time.Time
	Variants            []ProductImageVariant
}

func NewReadyProductImage(uploadID string, readyAt time.Time) (ProductImage, error) {
	parsed, err := uuid.Parse(uploadID)
	if err != nil || parsed == uuid.Nil || parsed.String() != uploadID ||
		readyAt.IsZero() || readyAt.Location() != time.UTC {
		return ProductImage{}, ErrInvalidProductImage
	}
	contentDigest := sha256.Sum256([]byte("ready:" + uploadID))
	variants := []ProductImageVariant{
		productImageVariant(uploadID, "thumbnail", 160, 120),
		productImageVariant(uploadID, "listing", 800, 600),
		productImageVariant(uploadID, "detail", 1600, 1200),
	}
	return ProductImage{
		UploadID: uploadID, DetectedContentType: "image/jpeg", FinalSizeBytes: 128,
		ContentSHA256: append([]byte(nil), contentDigest[:]...), ReadyAt: readyAt,
		Variants: variants,
	}, nil
}

func productImageVariant(uploadID string, name string, width int32, height int32) ProductImageVariant {
	digest := sha256.Sum256([]byte("variant:" + uploadID + ":" + name))
	return ProductImageVariant{
		VariantID: uuid.NewSHA1(uuid.NameSpaceOID, []byte("v2-029-product-image-variant:"+uploadID+":"+name)).String(),
		Name:      name, ContentSHA256: append([]byte(nil), digest[:]...),
		Width: width, Height: height, SafePublicRef: "/variants/" + name,
	}
}
