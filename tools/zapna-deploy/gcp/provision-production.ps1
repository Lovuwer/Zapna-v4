[CmdletBinding()]
param(
  [string]$ProjectId = "project-af259118-12be-4c1f-ad9",
  [string]$Region = "asia-south1",
  [string]$Zone = "asia-south1-a",
  [string]$Instance = "zapna-production"
)

$ErrorActionPreference = "Stop"
$Network = "zapna-production"
$Subnet = "zapna-production-mumbai"
$ServiceAccountName = "zapna-production"
$AddressName = "zapna-production-ip"
$KmsRing = "zapna-production"
$KmsKey = "openbao-unseal"
$BackupKmsKey = "backup-encryption"
$SnapshotPolicy = "zapna-production-daily"

function Invoke-Gcloud {
  param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
  & gcloud @Arguments
  if ($LASTEXITCODE -ne 0) {
    throw "gcloud command failed"
  }
}

function Test-GcloudResource {
  param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
  & gcloud @Arguments *> $null
  return $LASTEXITCODE -eq 0
}

Invoke-Gcloud config set project $ProjectId --quiet | Out-Null
Invoke-Gcloud services enable artifactregistry.googleapis.com compute.googleapis.com cloudkms.googleapis.com secretmanager.googleapis.com storage.googleapis.com --quiet | Out-Null

if (-not (Test-GcloudResource compute networks describe $Network --project $ProjectId)) {
  Invoke-Gcloud compute networks create $Network --project $ProjectId --subnet-mode custom --quiet | Out-Null
}
if (-not (Test-GcloudResource compute networks subnets describe $Subnet --project $ProjectId --region $Region)) {
  Invoke-Gcloud compute networks subnets create $Subnet --project $ProjectId --network $Network --region $Region --range 10.42.0.0/24 --enable-private-ip-google-access --quiet | Out-Null
}
if (-not (Test-GcloudResource compute firewall-rules describe zapna-production-web --project $ProjectId)) {
  Invoke-Gcloud compute firewall-rules create zapna-production-web --project $ProjectId --network $Network --direction INGRESS --action ALLOW --rules "tcp:80,tcp:443" --source-ranges 0.0.0.0/0 --target-tags zapna-production-web --quiet | Out-Null
}
if (-not (Test-GcloudResource compute firewall-rules describe zapna-production-iap-ssh --project $ProjectId)) {
  Invoke-Gcloud compute firewall-rules create zapna-production-iap-ssh --project $ProjectId --network $Network --direction INGRESS --action ALLOW --rules tcp:22 --source-ranges 35.235.240.0/20 --target-tags zapna-production-iap --quiet | Out-Null
}

$ServiceAccount = "$ServiceAccountName@$ProjectId.iam.gserviceaccount.com"
if (-not (Test-GcloudResource iam service-accounts describe $ServiceAccount --project $ProjectId)) {
  Invoke-Gcloud iam service-accounts create $ServiceAccountName --project $ProjectId --display-name "Zapna production runtime" --quiet | Out-Null
}

if (-not (Test-GcloudResource kms keyrings describe $KmsRing --project $ProjectId --location $Region)) {
  Invoke-Gcloud kms keyrings create $KmsRing --project $ProjectId --location $Region --quiet | Out-Null
}
foreach ($Key in @($KmsKey, $BackupKmsKey)) {
  if (-not (Test-GcloudResource kms keys describe $Key --project $ProjectId --keyring $KmsRing --location $Region)) {
    $NextRotation = [DateTimeOffset]::UtcNow.AddDays(90).ToString("yyyy-MM-ddTHH:mm:ssZ")
    Invoke-Gcloud kms keys create $Key --project $ProjectId --keyring $KmsRing --location $Region --purpose encryption --rotation-period 90d --next-rotation-time $NextRotation --quiet | Out-Null
  }
  Invoke-Gcloud kms keys add-iam-policy-binding $Key --project $ProjectId --keyring $KmsRing --location $Region --member "serviceAccount:$ServiceAccount" --role roles/cloudkms.cryptoKeyEncrypterDecrypter --quiet | Out-Null
  Invoke-Gcloud kms keys add-iam-policy-binding $Key --project $ProjectId --keyring $KmsRing --location $Region --member "serviceAccount:$ServiceAccount" --role roles/cloudkms.viewer --quiet | Out-Null
}
Invoke-Gcloud projects add-iam-policy-binding $ProjectId --member "serviceAccount:$ServiceAccount" --role roles/secretmanager.secretAccessor --condition None --quiet | Out-Null
Invoke-Gcloud projects add-iam-policy-binding $ProjectId --member "serviceAccount:$ServiceAccount" --role roles/artifactregistry.reader --condition None --quiet | Out-Null

if (-not (Test-GcloudResource compute addresses describe $AddressName --project $ProjectId --region $Region)) {
  Invoke-Gcloud compute addresses create $AddressName --project $ProjectId --region $Region --quiet | Out-Null
}
$StaticIp = (& gcloud compute addresses describe $AddressName --project $ProjectId --region $Region --format "value(address)").Trim()
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($StaticIp)) {
  throw "reserved production IP is unavailable"
}

$ProjectNumber = (& gcloud projects describe $ProjectId --format "value(projectNumber)").Trim()
if ($LASTEXITCODE -ne 0 -or $ProjectNumber -notmatch "^\d+$") {
  throw "project number is unavailable"
}
$BackupBucket = "zapna-production-backups-$ProjectNumber"
if (-not (Test-GcloudResource storage buckets describe "gs://$BackupBucket" --project $ProjectId)) {
  Invoke-Gcloud storage buckets create "gs://$BackupBucket" --project $ProjectId --location $Region --uniform-bucket-level-access --public-access-prevention --quiet | Out-Null
  Invoke-Gcloud storage buckets update "gs://$BackupBucket" --project $ProjectId --versioning --retention-period 30d --quiet | Out-Null
}
Invoke-Gcloud storage buckets add-iam-policy-binding "gs://$BackupBucket" --project $ProjectId --member "serviceAccount:$ServiceAccount" --role roles/storage.objectAdmin --quiet | Out-Null

if (-not (Test-GcloudResource compute resource-policies describe $SnapshotPolicy --project $ProjectId --region $Region)) {
  Invoke-Gcloud compute resource-policies create snapshot-schedule $SnapshotPolicy --project $ProjectId --region $Region --start-time 02:00 --daily-schedule --max-retention-days 14 --storage-location $Region --on-source-disk-delete keep-auto-snapshots --quiet | Out-Null
}

if (-not (Test-GcloudResource compute instances describe $Instance --project $ProjectId --zone $Zone)) {
  Invoke-Gcloud compute instances create $Instance --project $ProjectId --zone $Zone --machine-type n2-standard-4 --subnet $Subnet --address $StaticIp --service-account $ServiceAccount --scopes cloud-platform --tags "zapna-production-web,zapna-production-iap" --boot-disk-size 300GB --boot-disk-type pd-standard --image-family ubuntu-2404-lts-amd64 --image-project ubuntu-os-cloud --shielded-secure-boot --shielded-vtpm --shielded-integrity-monitoring --metadata "enable-oslogin=TRUE,block-project-ssh-keys=TRUE" --quiet | Out-Null
}

$Disk = (& gcloud compute instances describe $Instance --project $ProjectId --zone $Zone --format "value(disks[0].source.basename())").Trim()
if ($LASTEXITCODE -ne 0 -or [string]::IsNullOrWhiteSpace($Disk)) {
  throw "production boot disk is unavailable"
}
$Policies = & gcloud compute disks describe $Disk --project $ProjectId --zone $Zone --format "value(resourcePolicies.basename())"
if ($LASTEXITCODE -ne 0) {
  throw "production disk policy inventory failed"
}
if ($Policies -notcontains $SnapshotPolicy) {
  Invoke-Gcloud compute disks add-resource-policies $Disk --project $ProjectId --zone $Zone --resource-policies $SnapshotPolicy --quiet | Out-Null
}

[ordered]@{
  schema_version = "zapna.gcp-production.v1"
  instance = $Instance
  zone = $Zone
  static_ip = $StaticIp
  backup_bucket = $BackupBucket
  service_account = $ServiceAccount
} | ConvertTo-Json -Compress
