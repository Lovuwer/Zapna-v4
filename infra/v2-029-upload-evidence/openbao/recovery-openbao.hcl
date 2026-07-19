ui           = false
cluster_name = "zapna-v2-029-recovery"
log_level    = "info"

storage "raft" {
  path    = "/openbao/file"
  node_id = "zapna-v2-029-recovery"
}

listener "tcp" {
  address            = "0.0.0.0:8200"
  cluster_address    = "0.0.0.0:8201"
  disable_unauthed_generate_root_endpoints = true
  tls_cert_file      = "/run/secrets/upload_recovery_openbao_tls_cert"
  tls_key_file       = "/run/secrets/upload_recovery_openbao_tls_key"
  tls_client_ca_file = "/run/secrets/upload_recovery_internal_ca_cert"
  tls_min_version    = "tls12"
}

api_addr          = "https://recovery-openbao:8200"
cluster_addr      = "https://recovery-openbao:8201"
default_lease_ttl = "168h"
max_lease_ttl     = "720h"
