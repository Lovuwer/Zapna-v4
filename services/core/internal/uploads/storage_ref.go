package uploads

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/rand"
	"crypto/sha256"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"regexp"
	"strings"

	"github.com/zapna/core/internal/safecast"
)

const (
	storageReferenceDomain    = "zapna.upload.storage-ref"
	storageReferenceAlgorithm = "AES-256-GCM"
	storageReferenceVersion   = uint16(1)
	storageEnvelopeMagic      = "ZUSR"
	storagePlaintextMagic     = "ZUSRREF1"
)

type storageReferencePhase string

const (
	storageReferencePending   storageReferencePhase = "pending"
	storageReferenceFinalized storageReferencePhase = "finalized"
)

var (
	errStorageReferenceInvalid        = errors.New("storage reference is invalid")
	errStorageReferenceEncoding       = errors.New("storage reference encoding is invalid")
	errStorageReferenceAuthentication = errors.New("storage reference authentication failed")
	errStorageReferenceUnknownKey     = errors.New("storage reference key is unavailable")
	errStorageReferenceKeyring        = errors.New("storage reference keyring is invalid")
)

var storageReferenceKeyIDPattern = regexp.MustCompile(`^[a-z][a-z0-9_-]{0,63}$`)

type storageReferenceKey struct {
	ID       string
	Material []byte
}

type StorageReferenceKeyConfig struct {
	ID       string
	Material []byte
}

type storageReferenceKeyring struct {
	primaryID string
	keys      map[string][]byte
}

// StorageReferenceKeyring is an opaque configured keyring. Its cryptographic
// operations remain package-private; runtime composition can only pass it to
// upload storage constructors.
type StorageReferenceKeyring = storageReferenceKeyring

type storageReferenceContext struct {
	Scope    Scope
	UploadID string
	Kind     UploadKind
	Phase    storageReferencePhase
}

type storageReference struct {
	Provider  string
	Bucket    string
	ObjectKey string
	VersionID string
}

type storageReferenceEnvelope struct {
	Domain     string
	Algorithm  string
	Version    uint16
	KeyID      string
	Nonce      []byte
	Ciphertext []byte
}

type canonicalReferenceEnvelopeSpec struct {
	Domain    string
	Algorithm string
	Version   uint16
}

func newStorageReferenceKeyring(primary storageReferenceKey, decryptOnly ...storageReferenceKey) (*storageReferenceKeyring, error) {
	all := append([]storageReferenceKey{primary}, decryptOnly...)
	keys := make(map[string][]byte, len(all))
	materialOwners := make(map[[sha256.Size]byte]string, len(all))
	for _, key := range all {
		if !storageReferenceKeyIDPattern.MatchString(key.ID) || len(key.Material) != 32 {
			return nil, errStorageReferenceKeyring
		}
		if _, duplicate := keys[key.ID]; duplicate {
			return nil, errStorageReferenceKeyring
		}
		digest := sha256.Sum256(key.Material)
		if _, duplicate := materialOwners[digest]; duplicate {
			return nil, errStorageReferenceKeyring
		}
		keys[key.ID] = append([]byte(nil), key.Material...)
		materialOwners[digest] = key.ID
	}
	return &storageReferenceKeyring{primaryID: primary.ID, keys: keys}, nil
}

func NewStorageReferenceKeyring(primary StorageReferenceKeyConfig, decryptOnly ...StorageReferenceKeyConfig) (*StorageReferenceKeyring, error) {
	secondary := make([]storageReferenceKey, len(decryptOnly))
	for index, key := range decryptOnly {
		secondary[index] = storageReferenceKey{ID: key.ID, Material: key.Material}
	}
	return newStorageReferenceKeyring(
		storageReferenceKey{ID: primary.ID, Material: primary.Material},
		secondary...,
	)
}

func (keyring *storageReferenceKeyring) seal(context storageReferenceContext, reference storageReference) ([]byte, error) {
	if err := validateStorageReferenceContext(context); err != nil {
		return nil, err
	}
	if err := validateStorageReference(context.Phase, reference); err != nil {
		return nil, err
	}
	plaintext, err := marshalStorageReferencePlaintext(reference)
	if err != nil {
		return nil, err
	}
	return keyring.sealCanonicalReference(canonicalReferenceEnvelopeSpec{
		Domain: storageReferenceDomain, Algorithm: storageReferenceAlgorithm, Version: storageReferenceVersion,
	}, func(keyID string) ([]byte, error) {
		return storageReferenceAAD(context, keyID)
	}, plaintext)
}

func (keyring *storageReferenceKeyring) open(context storageReferenceContext, sealed []byte) (storageReference, error) {
	if err := validateStorageReferenceContext(context); err != nil {
		return storageReference{}, err
	}
	plaintext, _, err := keyring.openCanonicalReference(canonicalReferenceEnvelopeSpec{
		Domain: storageReferenceDomain, Algorithm: storageReferenceAlgorithm, Version: storageReferenceVersion,
	}, func(keyID string) ([]byte, error) {
		return storageReferenceAAD(context, keyID)
	}, sealed)
	if err != nil {
		return storageReference{}, err
	}
	reference, err := parseStorageReferencePlaintext(plaintext)
	if err != nil {
		return storageReference{}, err
	}
	if err := validateStorageReference(context.Phase, reference); err != nil {
		return storageReference{}, err
	}
	return reference, nil
}

func (keyring *storageReferenceKeyring) sealCanonicalReference(
	spec canonicalReferenceEnvelopeSpec,
	aadForKey func(string) ([]byte, error),
	plaintext []byte,
) ([]byte, error) {
	if keyring == nil || aadForKey == nil || !boundedExact(spec.Domain, 128) ||
		!boundedExact(spec.Algorithm, 64) || spec.Version == 0 {
		return nil, errStorageReferenceKeyring
	}
	key, ok := keyring.keys[keyring.primaryID]
	if !ok || len(key) != 32 {
		return nil, errStorageReferenceKeyring
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, fmt.Errorf("%w: cipher", errStorageReferenceKeyring)
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil {
		return nil, fmt.Errorf("%w: gcm", errStorageReferenceKeyring)
	}
	nonce := make([]byte, gcm.NonceSize())
	if _, err := io.ReadFull(rand.Reader, nonce); err != nil {
		return nil, fmt.Errorf("%w: nonce", errStorageReferenceInvalid)
	}
	aad, err := aadForKey(keyring.primaryID)
	if err != nil {
		return nil, err
	}
	return (storageReferenceEnvelope{
		Domain: spec.Domain, Algorithm: spec.Algorithm, Version: spec.Version,
		KeyID: keyring.primaryID, Nonce: nonce, Ciphertext: gcm.Seal(nil, nonce, plaintext, aad),
	}).marshal()
}

func (keyring *storageReferenceKeyring) openCanonicalReference(
	spec canonicalReferenceEnvelopeSpec,
	aadForKey func(string) ([]byte, error),
	sealed []byte,
) ([]byte, string, error) {
	if aadForKey == nil {
		return nil, "", errStorageReferenceInvalid
	}
	envelope, err := parseStorageReferenceEnvelope(sealed)
	if err != nil {
		return nil, "", err
	}
	if envelope.Domain != spec.Domain || envelope.Algorithm != spec.Algorithm || envelope.Version != spec.Version {
		return nil, "", errStorageReferenceAuthentication
	}
	if keyring == nil {
		return nil, "", errStorageReferenceUnknownKey
	}
	key, ok := keyring.keys[envelope.KeyID]
	if !ok {
		return nil, "", errStorageReferenceUnknownKey
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, "", errStorageReferenceAuthentication
	}
	gcm, err := cipher.NewGCM(block)
	if err != nil || len(envelope.Nonce) != gcm.NonceSize() {
		return nil, "", errStorageReferenceEncoding
	}
	aad, err := aadForKey(envelope.KeyID)
	if err != nil {
		return nil, "", err
	}
	plaintext, err := gcm.Open(nil, envelope.Nonce, envelope.Ciphertext, aad)
	if err != nil {
		return nil, "", errStorageReferenceAuthentication
	}
	return plaintext, envelope.KeyID, nil
}

func (keyring *storageReferenceKeyring) authenticateKeyID(context storageReferenceContext, sealed []byte) (string, error) {
	envelope, err := parseStorageReferenceEnvelope(sealed)
	if err != nil {
		return "", err
	}
	if _, err := keyring.open(context, sealed); err != nil {
		return "", err
	}
	return envelope.KeyID, nil
}

func validateStorageReferenceContext(context storageReferenceContext) error {
	if !context.Scope.Complete() ||
		!exactNonEmpty(context.UploadID) ||
		(context.Kind != KindStockSheet && context.Kind != KindProductImage) ||
		(context.Phase != storageReferencePending && context.Phase != storageReferenceFinalized) {
		return errStorageReferenceInvalid
	}
	return nil
}

func validateStorageReference(phase storageReferencePhase, reference storageReference) error {
	if reference.Provider != "s3" ||
		!boundedExact(reference.Bucket, 255) ||
		!boundedExact(reference.ObjectKey, 1024) {
		return errStorageReferenceInvalid
	}
	if phase == storageReferencePending && reference.VersionID != "" {
		return errStorageReferenceInvalid
	}
	if phase == storageReferenceFinalized && !validImmutableProviderVersion(reference.VersionID) {
		return errStorageReferenceInvalid
	}
	return nil
}

func validImmutableProviderVersion(value string) bool {
	return boundedExact(value, 1024) && value != "null"
}

func exactNonEmpty(value string) bool {
	return value != "" && value == strings.TrimSpace(value)
}

func boundedExact(value string, maximum int) bool {
	return exactNonEmpty(value) && len(value) <= maximum
}

func storageReferenceAAD(context storageReferenceContext, keyID string) ([]byte, error) {
	if err := validateStorageReferenceContext(context); err != nil {
		return nil, err
	}
	if !storageReferenceKeyIDPattern.MatchString(keyID) {
		return nil, errStorageReferenceInvalid
	}
	fields := [][]byte{
		[]byte(storageReferenceDomain),
		[]byte(storageReferenceAlgorithm),
		{byte(storageReferenceVersion >> 8), byte(storageReferenceVersion)},
		[]byte(keyID),
		[]byte(context.Scope.TenantID),
		[]byte(context.Scope.StoreID),
		[]byte(context.Scope.OutletID),
		[]byte(context.UploadID),
		[]byte(context.Kind),
		[]byte(context.Phase),
	}
	var encoded bytes.Buffer
	for _, field := range fields {
		if err := writeUint32Bytes(&encoded, field); err != nil {
			return nil, err
		}
	}
	return encoded.Bytes(), nil
}

func marshalStorageReferencePlaintext(reference storageReference) ([]byte, error) {
	var encoded bytes.Buffer
	encoded.WriteString(storagePlaintextMagic)
	for _, value := range []string{reference.Provider, reference.Bucket, reference.ObjectKey, reference.VersionID} {
		if err := writeUint32Bytes(&encoded, []byte(value)); err != nil {
			return nil, err
		}
	}
	return encoded.Bytes(), nil
}

func parseStorageReferencePlaintext(encoded []byte) (storageReference, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, len(storagePlaintextMagic))
	if _, err := io.ReadFull(reader, magic); err != nil || string(magic) != storagePlaintextMagic {
		return storageReference{}, errStorageReferenceEncoding
	}
	values := make([]string, 4)
	for index := range values {
		value, err := readUint32Bytes(reader, 4096)
		if err != nil {
			return storageReference{}, err
		}
		values[index] = string(value)
	}
	if reader.Len() != 0 {
		return storageReference{}, errStorageReferenceEncoding
	}
	return storageReference{
		Provider:  values[0],
		Bucket:    values[1],
		ObjectKey: values[2],
		VersionID: values[3],
	}, nil
}

func (envelope storageReferenceEnvelope) clone() storageReferenceEnvelope {
	envelope.Nonce = append([]byte(nil), envelope.Nonce...)
	envelope.Ciphertext = append([]byte(nil), envelope.Ciphertext...)
	return envelope
}

func (envelope storageReferenceEnvelope) marshal() ([]byte, error) {
	var encoded bytes.Buffer
	encoded.WriteString(storageEnvelopeMagic)
	if err := writeUint16Bytes(&encoded, []byte(envelope.Domain)); err != nil {
		return nil, err
	}
	if err := writeUint16Bytes(&encoded, []byte(envelope.Algorithm)); err != nil {
		return nil, err
	}
	if err := binary.Write(&encoded, binary.BigEndian, envelope.Version); err != nil {
		return nil, errStorageReferenceEncoding
	}
	if err := writeUint16Bytes(&encoded, []byte(envelope.KeyID)); err != nil {
		return nil, err
	}
	if err := writeUint16Bytes(&encoded, envelope.Nonce); err != nil {
		return nil, err
	}
	if err := writeUint32Bytes(&encoded, envelope.Ciphertext); err != nil {
		return nil, err
	}
	return encoded.Bytes(), nil
}

func parseStorageReferenceEnvelope(encoded []byte) (storageReferenceEnvelope, error) {
	reader := bytes.NewReader(encoded)
	magic := make([]byte, len(storageEnvelopeMagic))
	if _, err := io.ReadFull(reader, magic); err != nil || string(magic) != storageEnvelopeMagic {
		return storageReferenceEnvelope{}, errStorageReferenceEncoding
	}
	domain, err := readUint16Bytes(reader, 128)
	if err != nil {
		return storageReferenceEnvelope{}, err
	}
	algorithm, err := readUint16Bytes(reader, 64)
	if err != nil {
		return storageReferenceEnvelope{}, err
	}
	var version uint16
	if err := binary.Read(reader, binary.BigEndian, &version); err != nil {
		return storageReferenceEnvelope{}, errStorageReferenceEncoding
	}
	keyID, err := readUint16Bytes(reader, 64)
	if err != nil {
		return storageReferenceEnvelope{}, err
	}
	nonce, err := readUint16Bytes(reader, 64)
	if err != nil {
		return storageReferenceEnvelope{}, err
	}
	ciphertext, err := readUint32Bytes(reader, 16*1024)
	if err != nil {
		return storageReferenceEnvelope{}, err
	}
	if reader.Len() != 0 {
		return storageReferenceEnvelope{}, errStorageReferenceEncoding
	}
	return storageReferenceEnvelope{
		Domain:     string(domain),
		Algorithm:  string(algorithm),
		Version:    version,
		KeyID:      string(keyID),
		Nonce:      nonce,
		Ciphertext: ciphertext,
	}, nil
}

func writeUint16Bytes(writer io.Writer, value []byte) error {
	length, err := safecast.FromInt[uint16](len(value))
	if err != nil {
		return errStorageReferenceEncoding
	}
	if err := binary.Write(writer, binary.BigEndian, length); err != nil {
		return errStorageReferenceEncoding
	}
	if _, err := writer.Write(value); err != nil {
		return errStorageReferenceEncoding
	}
	return nil
}

func writeUint32Bytes(writer io.Writer, value []byte) error {
	length, err := safecast.FromInt[uint32](len(value))
	if err != nil {
		return errStorageReferenceEncoding
	}
	if err := binary.Write(writer, binary.BigEndian, length); err != nil {
		return errStorageReferenceEncoding
	}
	if _, err := writer.Write(value); err != nil {
		return errStorageReferenceEncoding
	}
	return nil
}

func readUint16Bytes(reader *bytes.Reader, maximum int) ([]byte, error) {
	var size uint16
	if err := binary.Read(reader, binary.BigEndian, &size); err != nil {
		return nil, errStorageReferenceEncoding
	}
	sizeValue, err := safecast.FromUint64[int](uint64(size))
	if err != nil {
		return nil, errStorageReferenceEncoding
	}
	return readExactBytes(reader, sizeValue, maximum)
}

func readUint32Bytes(reader *bytes.Reader, maximum int) ([]byte, error) {
	var size uint32
	if err := binary.Read(reader, binary.BigEndian, &size); err != nil {
		return nil, errStorageReferenceEncoding
	}
	sizeValue, err := safecast.FromUint64[int](uint64(size))
	if err != nil || sizeValue > maximum {
		return nil, errStorageReferenceEncoding
	}
	return readExactBytes(reader, sizeValue, maximum)
}

func readExactBytes(reader *bytes.Reader, size int, maximum int) ([]byte, error) {
	if size < 0 || size > maximum || size > reader.Len() {
		return nil, errStorageReferenceEncoding
	}
	value := make([]byte, size)
	if _, err := io.ReadFull(reader, value); err != nil {
		return nil, errStorageReferenceEncoding
	}
	return value, nil
}
