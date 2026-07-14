ui           = false
cluster_name = "zapna-v2-029-single-node"
log_level    = "info"

audit "file" "zapna-v2-029" {
  description = "V2-029 OpenBao audit output"
  options {
    file_path = "/openbao/logs/audit.log"
    log_raw   = "false"
    mode      = "0600"
  }
}

storage "raft" {
  path    = "/openbao/file"
  node_id = "zapna-v2-029-single-node"
}

listener "tcp" {
  address            = "0.0.0.0:8200"
  cluster_address    = "0.0.0.0:8201"
  disable_unauthed_generate_root_endpoints = true
  tls_cert_file      = "/run/secrets/openbao_tls_cert"
  tls_key_file       = "/run/secrets/openbao_tls_key"
  tls_client_ca_file = "/run/secrets/internal_ca_cert"
  tls_min_version    = "tls12"
}

api_addr          = "https://openbao:8200"
cluster_addr      = "https://openbao:8201"
default_lease_ttl = "168h"
max_lease_ttl     = "720h"
