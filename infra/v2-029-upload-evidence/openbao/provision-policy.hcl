path "sys/mounts/transit" {
  capabilities = ["create", "update", "read"]
}

path "sys/mounts/transit/tune" {
  capabilities = ["read"]
}

path "transit/keys/zapna-v2-029-upload" {
  capabilities = ["create", "update", "read"]
}

path "sys/policies/acl/zapna-v2-029-upload-runtime" {
  capabilities = ["create", "update", "read"]
}

path "auth/token/roles/zapna-v2-029-upload-runtime" {
  capabilities = ["create", "update", "read"]
}

path "auth/token/create/zapna-v2-029-upload-runtime" {
  capabilities = ["update"]
}
