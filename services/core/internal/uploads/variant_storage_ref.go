package uploads

import (
	"bytes"
	"strings"
)

const variantStorageReferenceDomain = "zapna.upload.variant-storage-ref.v1"

type variantStorageReferenceContext struct {
	Scope       Scope
	UploadID    string
	VariantName VariantName
	SHA256      string
	PublicRef   string
	OpaqueRef   string
}

func (keyring *storageReferenceKeyring) sealVariant(context variantStorageReferenceContext, reference storageReference) ([]byte, error) {
	if err := validateVariantStorageReferenceContext(context); err != nil {
		return nil, err
	}
	if err := validateStorageReference(storageReferenceFinalized, reference); err != nil ||
		!strings.HasSuffix(reference.ObjectKey, "/staging/"+context.OpaqueRef) {
		return nil, errStorageReferenceInvalid
	}
	plaintext, err := marshalStorageReferencePlaintext(reference)
	if err != nil {
		return nil, err
	}
	return keyring.sealCanonicalReference(variantReferenceEnvelopeSpec(), func(keyID string) ([]byte, error) {
		return variantStorageReferenceAAD(context, keyID)
	}, plaintext)
}

func (keyring *storageReferenceKeyring) openVariant(context variantStorageReferenceContext, sealed []byte) (storageReference, error) {
	if err := validateVariantStorageReferenceContext(context); err != nil {
		return storageReference{}, err
	}
	plaintext, _, err := keyring.openCanonicalReference(variantReferenceEnvelopeSpec(), func(keyID string) ([]byte, error) {
		return variantStorageReferenceAAD(context, keyID)
	}, sealed)
	if err != nil {
		return storageReference{}, err
	}
	reference, err := parseStorageReferencePlaintext(plaintext)
	if err != nil {
		return storageReference{}, err
	}
	if err := validateStorageReference(storageReferenceFinalized, reference); err != nil ||
		!strings.HasSuffix(reference.ObjectKey, "/staging/"+context.OpaqueRef) {
		return storageReference{}, errStorageReferenceInvalid
	}
	return reference, nil
}

func variantReferenceEnvelopeSpec() canonicalReferenceEnvelopeSpec {
	return canonicalReferenceEnvelopeSpec{
		Domain: variantStorageReferenceDomain, Algorithm: storageReferenceAlgorithm, Version: storageReferenceVersion,
	}
}

func validateVariantStorageReferenceContext(context variantStorageReferenceContext) error {
	if !context.Scope.Complete() || !boundedExact(context.UploadID, 128) ||
		!validLowercaseSHA256(context.SHA256) || !validLowercaseSHA256(context.OpaqueRef) ||
		!boundedExact(context.PublicRef, 4096) {
		return errStorageReferenceInvalid
	}
	if _, ok := imageVariantSpec(context.VariantName); !ok {
		return errStorageReferenceInvalid
	}
	return nil
}

func variantStorageReferenceAAD(context variantStorageReferenceContext, keyID string) ([]byte, error) {
	if err := validateVariantStorageReferenceContext(context); err != nil || !storageReferenceKeyIDPattern.MatchString(keyID) {
		return nil, errStorageReferenceInvalid
	}
	fields := [][]byte{
		[]byte(variantStorageReferenceDomain),
		[]byte(storageReferenceAlgorithm),
		{byte(storageReferenceVersion >> 8), byte(storageReferenceVersion)},
		[]byte(keyID),
		[]byte(context.Scope.TenantID),
		[]byte(context.Scope.StoreID),
		[]byte(context.Scope.OutletID),
		[]byte(context.UploadID),
		[]byte(context.VariantName),
		[]byte(context.SHA256),
		[]byte(context.PublicRef),
		[]byte(context.OpaqueRef),
	}
	var encoded bytes.Buffer
	for _, field := range fields {
		if err := writeUint32Bytes(&encoded, field); err != nil {
			return nil, err
		}
	}
	return encoded.Bytes(), nil
}
