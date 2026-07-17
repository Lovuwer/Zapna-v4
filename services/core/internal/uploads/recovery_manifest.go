package uploads

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strings"
	"time"

	"github.com/google/uuid"
)

const (
	recoveryManifestVersion      = 1
	recoveryManifestSourceSpec   = "V2-029"
	recoveryLogicalIDDomain      = "zapna.upload.recovery-logical-id.v1"
	recoveryManifestMaximumBytes = 64 << 20
)

var ErrRecoveryManifestInvalid = errors.New("recovery manifest is invalid")

type RecoveryManifest struct {
	Version                    int              `json:"version"`
	CreatedAt                  time.Time        `json:"created_at"`
	SourceSpec                 string           `json:"source_spec"`
	MaintenanceEpoch           string           `json:"maintenance_epoch"`
	DatabaseSnapshotID         string           `json:"database_snapshot_id"`
	ObjectCount                int              `json:"object_count"`
	TotalBytes                 int64            `json:"total_bytes"`
	Objects                    []RecoveryObject `json:"objects"`
	DatabaseSHA256             string           `json:"database_sha256"`
	OpenBaoSHA256              string           `json:"openbao_sha256"`
	DeploymentInventorySHA256  string           `json:"deployment_inventory_sha256"`
	StorageKeyringEscrowSHA256 string           `json:"storage_keyring_escrow_sha256"`
}

type RecoveryObject struct {
	LogicalID   string `json:"logical_id"`
	Kind        string `json:"kind"`
	Variant     string `json:"variant,omitempty"`
	Present     bool   `json:"present"`
	ContentType string `json:"content_type"`
	SHA256      string `json:"sha256"`
	SizeBytes   int64  `json:"size_bytes"`
	BackupPath  string `json:"backup_path"`
}

// recoveryObjectIdentity remains package-private so raw operational authority
// cannot enter the encrypted manifest through ordinary JSON marshaling.
type recoveryObjectIdentity struct {
	Scope    Scope
	UploadID string
	Kind     UploadKind
	Variant  VariantName
	Present  bool
}

func recoveryLogicalID(identity recoveryObjectIdentity) (string, error) {
	if !identity.Scope.CanonicalUUIDs() || !canonicalRecoveryUUID(identity.UploadID) ||
		(identity.Kind != KindStockSheet && identity.Kind != KindProductImage) {
		return "", ErrRecoveryManifestInvalid
	}
	if identity.Variant != "" {
		if identity.Kind != KindProductImage {
			return "", ErrRecoveryManifestInvalid
		}
		if _, ok := imageVariantSpec(identity.Variant); !ok {
			return "", ErrRecoveryManifestInvalid
		}
	}

	digest := sha256.New()
	_, _ = digest.Write([]byte(recoveryLogicalIDDomain))
	for _, field := range []string{
		identity.Scope.TenantID,
		identity.Scope.StoreID,
		identity.Scope.OutletID,
		identity.UploadID,
		string(identity.Kind),
		string(identity.Variant),
	} {
		if err := writeUint32Bytes(digest, []byte(field)); err != nil {
			return "", ErrRecoveryManifestInvalid
		}
	}
	return hex.EncodeToString(digest.Sum(nil)), nil
}

func recoveryBackupPath(logicalID string) (string, error) {
	if !validLowercaseSHA256(logicalID) {
		return "", ErrRecoveryManifestInvalid
	}
	return "objects/" + logicalID[:2] + "/" + logicalID, nil
}

func ParseRecoveryManifest(reader io.Reader) (RecoveryManifest, error) {
	if reader == nil {
		return RecoveryManifest{}, ErrRecoveryManifestInvalid
	}
	encoded, err := io.ReadAll(io.LimitReader(reader, recoveryManifestMaximumBytes+1))
	if err != nil || len(encoded) > recoveryManifestMaximumBytes {
		return RecoveryManifest{}, ErrRecoveryManifestInvalid
	}
	if rejectRecoveryManifestDuplicateFields(encoded) != nil {
		return RecoveryManifest{}, fmt.Errorf("%w: duplicate field", ErrRecoveryManifestInvalid)
	}
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	decoder.DisallowUnknownFields()
	var manifest RecoveryManifest
	if err := decoder.Decode(&manifest); err != nil {
		return RecoveryManifest{}, fmt.Errorf("%w: decode", ErrRecoveryManifestInvalid)
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return RecoveryManifest{}, fmt.Errorf("%w: trailing data", ErrRecoveryManifestInvalid)
	}
	if err := validateRecoveryManifest(manifest); err != nil {
		return RecoveryManifest{}, err
	}
	return manifest, nil
}

func rejectRecoveryManifestDuplicateFields(encoded []byte) error {
	decoder := json.NewDecoder(bytes.NewReader(encoded))
	if err := walkRecoveryManifestJSON(decoder); err != nil {
		return err
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); !errors.Is(err, io.EOF) {
		return ErrRecoveryManifestInvalid
	}
	return nil
}

func walkRecoveryManifestJSON(decoder *json.Decoder) error {
	token, err := decoder.Token()
	if err != nil {
		return ErrRecoveryManifestInvalid
	}
	delim, ok := token.(json.Delim)
	if !ok {
		return nil
	}
	switch delim {
	case '{':
		seen := make(map[string]struct{})
		for decoder.More() {
			keyToken, err := decoder.Token()
			key, ok := keyToken.(string)
			if err != nil || !ok {
				return ErrRecoveryManifestInvalid
			}
			if _, duplicate := seen[key]; duplicate {
				return ErrRecoveryManifestInvalid
			}
			seen[key] = struct{}{}
			if err := walkRecoveryManifestJSON(decoder); err != nil {
				return err
			}
		}
		closeToken, err := decoder.Token()
		if err != nil || closeToken != json.Delim('}') {
			return ErrRecoveryManifestInvalid
		}
	case '[':
		for decoder.More() {
			if err := walkRecoveryManifestJSON(decoder); err != nil {
				return err
			}
		}
		closeToken, err := decoder.Token()
		if err != nil || closeToken != json.Delim(']') {
			return ErrRecoveryManifestInvalid
		}
	default:
		return ErrRecoveryManifestInvalid
	}
	return nil
}

func validateRecoveryManifest(manifest RecoveryManifest) error {
	if manifest.Version != recoveryManifestVersion ||
		manifest.CreatedAt.IsZero() ||
		manifest.SourceSpec != recoveryManifestSourceSpec ||
		!canonicalRecoveryUUID(manifest.MaintenanceEpoch) ||
		!boundedExact(manifest.DatabaseSnapshotID, 255) ||
		manifest.ObjectCount < 0 ||
		manifest.TotalBytes < 0 ||
		manifest.ObjectCount != len(manifest.Objects) ||
		!validLowercaseSHA256(manifest.DatabaseSHA256) ||
		!validLowercaseSHA256(manifest.OpenBaoSHA256) ||
		!validLowercaseSHA256(manifest.DeploymentInventorySHA256) ||
		!validLowercaseSHA256(manifest.StorageKeyringEscrowSHA256) {
		return ErrRecoveryManifestInvalid
	}

	seenLogicalIDs := make(map[string]struct{}, len(manifest.Objects))
	seenPaths := make(map[string]struct{}, len(manifest.Objects))
	var totalBytes int64
	previousLogicalID := ""
	for _, object := range manifest.Objects {
		if previousLogicalID != "" && object.LogicalID <= previousLogicalID {
			return ErrRecoveryManifestInvalid
		}
		previousLogicalID = object.LogicalID
		if !validLowercaseSHA256(object.LogicalID) {
			return ErrRecoveryManifestInvalid
		}
		expectedPath, err := recoveryBackupPath(object.LogicalID)
		if err != nil || object.BackupPath != expectedPath {
			return ErrRecoveryManifestInvalid
		}
		if _, duplicate := seenLogicalIDs[object.LogicalID]; duplicate {
			return ErrRecoveryManifestInvalid
		}
		if _, collision := seenPaths[object.BackupPath]; collision {
			return ErrRecoveryManifestInvalid
		}
		seenLogicalIDs[object.LogicalID] = struct{}{}
		seenPaths[object.BackupPath] = struct{}{}

		kind := UploadKind(object.Kind)
		if kind != KindStockSheet && kind != KindProductImage {
			return ErrRecoveryManifestInvalid
		}
		variant := VariantName(object.Variant)
		if variant != "" {
			if kind != KindProductImage {
				return ErrRecoveryManifestInvalid
			}
			if _, ok := imageVariantSpec(variant); !ok {
				return ErrRecoveryManifestInvalid
			}
		}
		if !object.Present {
			if variant != "" || object.ContentType != "" || object.SHA256 != "" || object.SizeBytes != 0 {
				return ErrRecoveryManifestInvalid
			}
			continue
		}
		if object.SizeBytes <= 0 || !validLowercaseSHA256(object.SHA256) ||
			!validRecoveryContentType(kind, variant, object.ContentType) ||
			totalBytes > math.MaxInt64-object.SizeBytes {
			return ErrRecoveryManifestInvalid
		}
		totalBytes += object.SizeBytes
	}
	if totalBytes != manifest.TotalBytes {
		return ErrRecoveryManifestInvalid
	}
	return nil
}

// validateRecoveryManifestInventory binds the privacy-safe manifest inventory
// one-to-one to authoritative database identities without serializing raw IDs.
func validateRecoveryManifestInventory(manifest RecoveryManifest, identities []recoveryObjectIdentity) error {
	if err := validateRecoveryManifest(manifest); err != nil || len(identities) != len(manifest.Objects) {
		return ErrRecoveryManifestInvalid
	}
	expected := make(map[string]recoveryObjectIdentity, len(identities))
	for _, identity := range identities {
		logicalID, err := recoveryLogicalID(identity)
		if err != nil {
			return ErrRecoveryManifestInvalid
		}
		if _, duplicateOrCollision := expected[logicalID]; duplicateOrCollision {
			return ErrRecoveryManifestInvalid
		}
		expected[logicalID] = identity
	}
	for _, object := range manifest.Objects {
		identity, ok := expected[object.LogicalID]
		if !ok || object.Kind != string(identity.Kind) || object.Variant != string(identity.Variant) ||
			object.Present != identity.Present {
			return ErrRecoveryManifestInvalid
		}
		delete(expected, object.LogicalID)
	}
	if len(expected) != 0 {
		return ErrRecoveryManifestInvalid
	}
	return nil
}

func sortRecoveryObjects(objects []RecoveryObject) {
	sort.Slice(objects, func(left, right int) bool {
		return objects[left].LogicalID < objects[right].LogicalID
	})
}

func validRecoveryContentType(kind UploadKind, variant VariantName, contentType string) bool {
	if !boundedExact(contentType, 255) || strings.ContainsAny(contentType, "\r\n") {
		return false
	}
	if variant != "" {
		return contentType == MIMEImageJPEG || contentType == MIMEImagePNG
	}
	return containsExact(AllowedContentTypes(kind), contentType)
}

func canonicalRecoveryUUID(value string) bool {
	parsed, err := uuid.Parse(value)
	return err == nil && parsed != uuid.Nil && parsed.String() == value
}
