package uploads

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io"

	"github.com/zapna/core/internal/safefile"
)

const maximumStorageReferenceKeyringFileBytes = 16 * 1024

type storageReferenceKeyringFile struct {
	SchemaVersion string                     `json:"schema_version"`
	Synthetic     *bool                      `json:"synthetic"`
	Primary       *storageReferenceKeyFile   `json:"primary"`
	DecryptOnly   *[]storageReferenceKeyFile `json:"decrypt_only"`
}

type storageReferenceKeyFile struct {
	ID        string `json:"id"`
	KeyBase64 string `json:"key_base64"`
}

// LoadStorageReferenceKeyringFile loads the V2-029 production-mounted keyring
// without exposing key material through environment configuration. Synthetic
// release-candidate keyrings are never production activation authority.
func LoadStorageReferenceKeyringFile(path string) (*StorageReferenceKeyring, error) {
	return loadStorageReferenceKeyringFile(path, false)
}

// LoadSyntheticStorageReferenceKeyringFile loads a keyring that is explicitly
// marked as synthetic. Callers must independently gate this authority to an
// isolated local or test runtime.
func LoadSyntheticStorageReferenceKeyringFile(path string) (*StorageReferenceKeyring, error) {
	return loadStorageReferenceKeyringFile(path, true)
}

func loadStorageReferenceKeyringFile(path string, requireSynthetic bool) (*StorageReferenceKeyring, error) {
	data, err := safefile.ReadExactLineWithinParent(path, maximumStorageReferenceKeyringFileBytes)
	if err != nil {
		return nil, errors.New("storage reference keyring unavailable")
	}
	var document storageReferenceKeyringFile
	decoder := json.NewDecoder(bytes.NewReader(data))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&document); err != nil {
		return nil, errors.New("storage reference keyring invalid")
	}
	if err := decoder.Decode(&struct{}{}); err != io.EOF ||
		document.SchemaVersion != "v2-029.storage-reference-keyring.v1" ||
		document.Synthetic == nil || *document.Synthetic != requireSynthetic || document.Primary == nil || document.DecryptOnly == nil ||
		len(*document.DecryptOnly) > 16 {
		return nil, errors.New("storage reference keyring invalid")
	}
	primary, err := storageReferenceKeyConfigFromFile(*document.Primary)
	if err != nil {
		return nil, errors.New("storage reference keyring invalid")
	}
	decryptOnly := make([]StorageReferenceKeyConfig, len(*document.DecryptOnly))
	for index, key := range *document.DecryptOnly {
		decryptOnly[index], err = storageReferenceKeyConfigFromFile(key)
		if err != nil {
			return nil, errors.New("storage reference keyring invalid")
		}
	}
	keyring, err := NewStorageReferenceKeyring(primary, decryptOnly...)
	if err != nil {
		return nil, errors.New("storage reference keyring invalid")
	}
	return keyring, nil
}

func storageReferenceKeyConfigFromFile(key storageReferenceKeyFile) (StorageReferenceKeyConfig, error) {
	material, err := base64.StdEncoding.DecodeString(key.KeyBase64)
	if err != nil || len(material) != 32 || base64.StdEncoding.EncodeToString(material) != key.KeyBase64 {
		return StorageReferenceKeyConfig{}, errors.New("storage reference key invalid")
	}
	return StorageReferenceKeyConfig{ID: key.ID, Material: material}, nil
}
