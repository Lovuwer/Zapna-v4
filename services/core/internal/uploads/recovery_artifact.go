package uploads

import (
	"crypto/subtle"
	"encoding/hex"
	"hash"
)

const (
	recoveryDatabaseFilename             = "postgres.dump"
	recoveryOpenBaoFilename              = "openbao.snapshot"
	recoveryDeploymentInventoryFilename  = "deployment-inventory.json"
	recoveryStorageKeyringEscrowFilename = "storage-keyring-escrow.json"

	recoverySnapshotMaximumBytes = int64(64 * 1024 * 1024 * 1024)
	recoveryMetadataMaximumBytes = int64(32 * 1024 * 1024)
)

type recoveryArtifactSpec struct {
	name         string
	sourcePath   string
	expectedHash string
	maximumBytes int64
}

func recoveryArtifactFilenames() []string {
	return []string{
		recoveryDatabaseFilename,
		recoveryOpenBaoFilename,
		recoveryDeploymentInventoryFilename,
		recoveryStorageKeyringEscrowFilename,
	}
}

func recoveryManifestArtifacts(manifest RecoveryManifest) []recoveryArtifactSpec {
	return []recoveryArtifactSpec{
		{
			name: recoveryDatabaseFilename, expectedHash: manifest.DatabaseSHA256,
			maximumBytes: recoverySnapshotMaximumBytes,
		},
		{
			name: recoveryOpenBaoFilename, expectedHash: manifest.OpenBaoSHA256,
			maximumBytes: recoverySnapshotMaximumBytes,
		},
		{
			name: recoveryDeploymentInventoryFilename, expectedHash: manifest.DeploymentInventorySHA256,
			maximumBytes: recoveryMetadataMaximumBytes,
		},
		{
			name: recoveryStorageKeyringEscrowFilename, expectedHash: manifest.StorageKeyringEscrowSHA256,
			maximumBytes: recoveryMetadataMaximumBytes,
		},
	}
}

func knownRecoveryArtifact(name string) bool {
	for _, allowed := range recoveryArtifactFilenames() {
		if name == allowed {
			return true
		}
	}
	return false
}

func recoveryDigestMatches(digest hash.Hash, expected string) bool {
	return subtle.ConstantTimeCompare(
		[]byte(hex.EncodeToString(digest.Sum(nil))),
		[]byte(expected),
	) == 1
}
