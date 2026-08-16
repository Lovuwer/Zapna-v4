#!/usr/bin/env bash
set -euo pipefail

PROJECT_ID=${ZAPNA_PROJECT_ID:-project-af259118-12be-4c1f-ad9}
REGION=${ZAPNA_REGION:-asia-south1}
ZONE=${ZAPNA_ZONE:-asia-south1-a}
INSTANCE=${ZAPNA_INSTANCE:-zapna-production}
NETWORK=${ZAPNA_NETWORK:-zapna-production}
SUBNET=${ZAPNA_SUBNET:-zapna-production-mumbai}
SERVICE_ACCOUNT_NAME=${ZAPNA_SERVICE_ACCOUNT_NAME:-zapna-production}
ADDRESS_NAME=${ZAPNA_ADDRESS_NAME:-zapna-production-ip}
KMS_RING=${ZAPNA_KMS_RING:-zapna-production}
KMS_KEY=${ZAPNA_KMS_KEY:-openbao-unseal}
BACKUP_KMS_KEY=${ZAPNA_BACKUP_KMS_KEY:-backup-encryption}
SNAPSHOT_POLICY=${ZAPNA_SNAPSHOT_POLICY:-zapna-production-daily}

exists() {
  "$@" >/dev/null 2>&1
}

gcloud config set project "$PROJECT_ID" >/dev/null
gcloud services enable \
  artifactregistry.googleapis.com \
  compute.googleapis.com \
  cloudkms.googleapis.com \
  secretmanager.googleapis.com \
  storage.googleapis.com >/dev/null

if ! exists gcloud compute networks describe "$NETWORK"; then
  gcloud compute networks create "$NETWORK" --subnet-mode=custom >/dev/null
fi
if ! exists gcloud compute networks subnets describe "$SUBNET" --region "$REGION"; then
  gcloud compute networks subnets create "$SUBNET" \
    --network "$NETWORK" \
    --region "$REGION" \
    --range 10.42.0.0/24 \
    --enable-private-ip-google-access >/dev/null
fi
if ! exists gcloud compute firewall-rules describe zapna-production-web; then
  gcloud compute firewall-rules create zapna-production-web \
    --network "$NETWORK" \
    --direction INGRESS \
    --action ALLOW \
    --rules tcp:80,tcp:443 \
    --source-ranges 0.0.0.0/0 \
    --target-tags zapna-production-web >/dev/null
fi
if ! exists gcloud compute firewall-rules describe zapna-production-iap-ssh; then
  gcloud compute firewall-rules create zapna-production-iap-ssh \
    --network "$NETWORK" \
    --direction INGRESS \
    --action ALLOW \
    --rules tcp:22 \
    --source-ranges 35.235.240.0/20 \
    --target-tags zapna-production-iap >/dev/null
fi

SERVICE_ACCOUNT="${SERVICE_ACCOUNT_NAME}@${PROJECT_ID}.iam.gserviceaccount.com"
if ! exists gcloud iam service-accounts describe "$SERVICE_ACCOUNT"; then
  gcloud iam service-accounts create "$SERVICE_ACCOUNT_NAME" \
    --display-name "Zapna production runtime" >/dev/null
fi

if ! exists gcloud kms keyrings describe "$KMS_RING" --location "$REGION"; then
  gcloud kms keyrings create "$KMS_RING" --location "$REGION" >/dev/null
fi
for key in "$KMS_KEY" "$BACKUP_KMS_KEY"; do
  if ! exists gcloud kms keys describe "$key" --keyring "$KMS_RING" --location "$REGION"; then
    gcloud kms keys create "$key" \
      --keyring "$KMS_RING" \
      --location "$REGION" \
      --purpose encryption \
      --rotation-period 90d \
      --next-rotation-time "$(date -u -d '+90 days' +%Y-%m-%dT%H:%M:%SZ)" >/dev/null
  fi
  gcloud kms keys add-iam-policy-binding "$key" \
    --keyring "$KMS_RING" \
    --location "$REGION" \
    --member "serviceAccount:$SERVICE_ACCOUNT" \
    --role roles/cloudkms.cryptoKeyEncrypterDecrypter >/dev/null
  gcloud kms keys add-iam-policy-binding "$key" \
    --keyring "$KMS_RING" \
    --location "$REGION" \
    --member "serviceAccount:$SERVICE_ACCOUNT" \
    --role roles/cloudkms.viewer >/dev/null
done
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member "serviceAccount:$SERVICE_ACCOUNT" \
  --role roles/secretmanager.secretAccessor \
  --condition=None >/dev/null
gcloud projects add-iam-policy-binding "$PROJECT_ID" \
  --member "serviceAccount:$SERVICE_ACCOUNT" \
  --role roles/artifactregistry.reader \
  --condition=None >/dev/null

if ! exists gcloud compute addresses describe "$ADDRESS_NAME" --region "$REGION"; then
  gcloud compute addresses create "$ADDRESS_NAME" --region "$REGION" >/dev/null
fi
STATIC_IP=$(gcloud compute addresses describe "$ADDRESS_NAME" --region "$REGION" --format='value(address)')

PROJECT_NUMBER=$(gcloud projects describe "$PROJECT_ID" --format='value(projectNumber)')
BACKUP_BUCKET="zapna-production-backups-${PROJECT_NUMBER}"
if ! exists gcloud storage buckets describe "gs://${BACKUP_BUCKET}"; then
  gcloud storage buckets create "gs://${BACKUP_BUCKET}" \
    --project "$PROJECT_ID" \
    --location "$REGION" \
    --uniform-bucket-level-access \
    --public-access-prevention >/dev/null
  gcloud storage buckets update "gs://${BACKUP_BUCKET}" \
    --versioning \
    --retention-period=30d >/dev/null
fi
gcloud storage buckets add-iam-policy-binding "gs://${BACKUP_BUCKET}" \
  --member "serviceAccount:$SERVICE_ACCOUNT" \
  --role roles/storage.objectAdmin >/dev/null

if ! exists gcloud compute resource-policies describe "$SNAPSHOT_POLICY" --region "$REGION"; then
  gcloud compute resource-policies create snapshot-schedule "$SNAPSHOT_POLICY" \
    --region "$REGION" \
    --start-time 02:00 \
    --daily-schedule \
    --max-retention-days 14 \
    --storage-location "$REGION" \
    --on-source-disk-delete keep-auto-snapshots >/dev/null
fi

if ! exists gcloud compute instances describe "$INSTANCE" --zone "$ZONE"; then
  gcloud compute instances create "$INSTANCE" \
    --zone "$ZONE" \
    --machine-type n2-standard-4 \
    --network-interface "subnet=${SUBNET},address=${STATIC_IP}" \
    --service-account "$SERVICE_ACCOUNT" \
    --scopes cloud-platform \
    --tags zapna-production-web,zapna-production-iap \
    --boot-disk-size 300GB \
    --boot-disk-type pd-standard \
    --image-family ubuntu-2404-lts-amd64 \
    --image-project ubuntu-os-cloud \
    --shielded-secure-boot \
    --shielded-vtpm \
    --shielded-integrity-monitoring \
    --metadata enable-oslogin=TRUE,block-project-ssh-keys=TRUE >/dev/null
fi

DISK=$(gcloud compute instances describe "$INSTANCE" --zone "$ZONE" --format='value(disks[0].source.basename())')
if ! gcloud compute disks describe "$DISK" --zone "$ZONE" \
  --format='value(resourcePolicies.basename())' | grep -Fx "$SNAPSHOT_POLICY" >/dev/null
then
  gcloud compute disks add-resource-policies "$DISK" \
    --zone "$ZONE" \
    --resource-policies "$SNAPSHOT_POLICY" >/dev/null
fi

jq -n \
  --arg instance "$INSTANCE" \
  --arg zone "$ZONE" \
  --arg static_ip "$STATIC_IP" \
  --arg backup_bucket "$BACKUP_BUCKET" \
  --arg service_account "$SERVICE_ACCOUNT" \
  '{
    schema_version:"zapna.gcp-production.v1",
    instance:$instance,
    zone:$zone,
    static_ip:$static_ip,
    backup_bucket:$backup_bucket,
    service_account:$service_account
  }'
