param(
    [Parameter(Mandatory = $true)]
    [string]$OutputDirectory
)

$ErrorActionPreference = 'Stop'
$acceptedSha = 'fce7475ddae3780138431cf3b5971c0c6e75ea12'
$staleSha = '5acb6bd7460441831fc7976d849dd430417d4ae3'
$oldMigration = 'services/core/migrations/202607200068_v2_068_order_root.sql'
$newMigration = 'services/core/migrations/202607300068_v2_068_stock_account_rebase.sql'
$utf8NoBom = New-Object System.Text.UTF8Encoding($false)

function Invoke-Git {
    param([Parameter(ValueFromRemainingArguments = $true)][string[]]$Arguments)
    $lines = & git @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "git $($Arguments -join ' ') failed with exit $LASTEXITCODE"
    }
    return @($lines)
}

function Write-AuditOutput {
    param([string]$Name, [string[]]$Lines)
    $path = Join-Path $OutputDirectory $Name
    while ($Lines.Count -gt 0 -and $Lines[-1] -eq '') {
        $Lines = @($Lines | Select-Object -First ($Lines.Count - 1))
    }
    [System.IO.File]::WriteAllText(
        $path,
        (($Lines -join "`n") + "`n"),
        $utf8NoBom
    )
}

if (Test-Path -LiteralPath $OutputDirectory) {
    throw "OutputDirectory must not already exist."
}
New-Item -ItemType Directory -Path $OutputDirectory | Out-Null

Write-AuditOutput 'audit-base.txt' (Invoke-Git rev-parse $acceptedSha)
Write-AuditOutput 'git-head.txt' (Invoke-Git rev-parse HEAD)
Write-AuditOutput 'git-status-short.txt' (Invoke-Git status --short)
Write-AuditOutput 'git-branch-avv.txt' (Invoke-Git branch -avv)
Write-AuditOutput 'git-worktree-list-porcelain.txt' (
    Invoke-Git worktree list --porcelain
)
Write-AuditOutput 'git-for-each-ref.txt' (
    Invoke-Git for-each-ref '--format=%(refname)'
)
Write-AuditOutput 'merge-base.txt' (Invoke-Git merge-base $acceptedSha $staleSha)
Write-AuditOutput 'stale-log.txt' (
    Invoke-Git log '--format=%H %s' "$acceptedSha..$staleSha"
)
Write-AuditOutput 'stale-migration-diff.txt' (
    Invoke-Git diff --name-status "$acceptedSha...$staleSha" -- services/core/migrations
)

$refRows = @()
foreach ($ref in (Invoke-Git for-each-ref '--format=%(refname)' | Sort-Object)) {
    foreach ($path in (
        Invoke-Git ls-tree -r --name-only $ref -- services/core/migrations |
            Where-Object { $_ -match '202607(20|30)0068' } |
            Sort-Object
    )) {
        $refRows += "$ref`t$path"
    }
}
Write-AuditOutput 'ref-migration-inventory.txt' $refRows

$worktreeRows = @()
$worktreePaths = Invoke-Git worktree list --porcelain |
    Where-Object { $_ -like 'worktree *' } |
    ForEach-Object { $_.Substring(9) } |
    Sort-Object
foreach ($path in $worktreePaths) {
    $head = (Invoke-Git -Arguments @('-C', $path, 'rev-parse', 'HEAD'))[0]
    $oldPresent = Test-Path -LiteralPath (Join-Path $path $oldMigration)
    $newPresent = @(
        Get-ChildItem (Join-Path $path 'services/core/migrations') `
            -File -Filter '202607300068*' -ErrorAction SilentlyContinue
    ).Count -gt 0
    $worktreeRows += (
        "$head`told=$($oldPresent.ToString().ToLower())" +
        "`tnew=$($newPresent.ToString().ToLower())"
    )
}
Write-AuditOutput 'worktree-migration-inventory.txt' $worktreeRows
if (
    @($refRows | Where-Object { $_ -match '202607300068' }).Count -gt 0 -or
    @($worktreeRows | Where-Object { $_ -like '*new=true' }).Count -gt 0
) {
    throw "$newMigration is already present outside the reserved audit slice."
}

$acceptedExtract = Join-Path $OutputDirectory 'accepted'
$acceptedTar = Join-Path $OutputDirectory 'accepted.tar'
New-Item -ItemType Directory -Path $acceptedExtract | Out-Null
& git archive --format=tar --output=$acceptedTar $acceptedSha `
    docs/plans/phase1-execution-program.md `
    docs/specs/V2-024-universal-catalog-data-model.md `
    docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md `
    docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md `
    docs/release
if ($LASTEXITCODE -ne 0) {
    throw "git archive for accepted source failed with exit $LASTEXITCODE"
}
& tar -xf $acceptedTar -C $acceptedExtract
if ($LASTEXITCODE -ne 0) {
    throw "tar extraction for accepted source failed with exit $LASTEXITCODE"
}

$authorityRows = Get-FileHash `
    (Join-Path $acceptedExtract 'docs/plans/phase1-execution-program.md'), `
    (Join-Path $acceptedExtract 'docs/specs/V2-024-universal-catalog-data-model.md'), `
    (Join-Path $acceptedExtract 'docs/specs/V2-025-catalog-ingestion-moderation-and-dedup.md'), `
    (Join-Path $acceptedExtract 'docs/specs/V2-068-server-cart-checkout-and-stock-commitments.md') `
    -Algorithm SHA256 |
    Sort-Object Path |
    ForEach-Object {
        $relative = $_.Path.Substring($acceptedExtract.Length + 1).Replace('\', '/')
        "$($_.Hash.ToLower())`t$relative"
    }
Write-AuditOutput 'authority-hashes.txt' $authorityRows

$releaseRoot = Join-Path $acceptedExtract 'docs/release'
$releaseRows = @()
$migrationMatches = Get-ChildItem $releaseRoot -Recurse -Filter '*.json' |
    Select-String -Pattern '202607(20|30)0068'
$releaseRows += "migration_name_matches=$(@($migrationMatches).Count)"
Get-ChildItem $releaseRoot -Recurse -Filter 'release-manifest*.json' |
    Sort-Object FullName |
    ForEach-Object {
        $json = Get-Content -Raw $_.FullName | ConvertFrom-Json
        $status = if ($json.production_enablement) {
            $json.production_enablement.status
        } else {
            'absent'
        }
        $releaseRows += (
            "manifest`t$($_.Name)`t$($json.environment)`t$status`t$($json.commit_sha)"
        )
    }
Get-ChildItem `
    (Join-Path $releaseRoot 'production-readiness/v2-004/evidence/migration-authority/candidates') `
    -Recurse -Filter 'migration.json' |
    Sort-Object FullName |
    ForEach-Object {
        $json = Get-Content -Raw $_.FullName | ConvertFrom-Json
        $candidate = Split-Path (Split-Path $_.DirectoryName -Parent) -Leaf
        $prior = if ($null -eq $json.prior_goose_version) {
            'absent'
        } else {
            $json.prior_goose_version
        }
        $final = if ($null -eq $json.final_goose_version) {
            'absent'
        } else {
            $json.final_goose_version
        }
        $exit = if ($null -eq $json.exit_code) {
            'absent'
        } else {
            $json.exit_code
        }
        $releaseRows += (
            "v2-004-candidate`t$candidate`t$prior`t$final`t$exit"
        )
    }
Write-AuditOutput 'release-evidence-inventory.txt' $releaseRows

$staleExtract = Join-Path $OutputDirectory 'stale'
$staleTar = Join-Path $OutputDirectory 'stale.tar'
New-Item -ItemType Directory -Path $staleExtract | Out-Null
& git archive --format=tar --output=$staleTar $staleSha $oldMigration
if ($LASTEXITCODE -ne 0) {
    throw "git archive for stale source failed with exit $LASTEXITCODE"
}
& tar -xf $staleTar -C $staleExtract
if ($LASTEXITCODE -ne 0) {
    throw "tar extraction for stale source failed with exit $LASTEXITCODE"
}
$oldHash = (
    Get-FileHash (Join-Path $staleExtract $oldMigration) -Algorithm SHA256
).Hash.ToLower()
Write-AuditOutput 'stale-migration-source-sha256.txt' @(
    "$oldHash`t$oldMigration"
)

$manifestPath = Join-Path $PSScriptRoot 'migration-authority.json'
$manifest = Get-Content -Raw $manifestPath | ConvertFrom-Json
$dynamicOutputs = @(
    'outputs/git-branch-avv.txt',
    'outputs/git-for-each-ref.txt',
    'outputs/git-head.txt',
    'outputs/git-status-short.txt',
    'outputs/git-worktree-list-porcelain.txt',
    'outputs/ref-migration-inventory.txt',
    'outputs/worktree-migration-inventory.txt'
)
foreach ($entry in $manifest.retained_output_sha256.psobject.Properties) {
    if ($dynamicOutputs -contains $entry.Name) {
        continue
    }
    $actual = (
        Get-FileHash (Join-Path $OutputDirectory (Split-Path $entry.Name -Leaf)) `
            -Algorithm SHA256
    ).Hash.ToLower()
    if ($actual -ne $entry.Value) {
        throw "$($entry.Name) hash mismatch: expected $($entry.Value), got $actual."
    }
}
$scriptHash = (Get-FileHash $PSCommandPath -Algorithm SHA256).Hash.ToLower()
if ($scriptHash -ne $manifest.replay.script_sha256) {
    throw "Replay script hash mismatch."
}

Get-ChildItem $OutputDirectory -File -Filter '*.txt' |
    Sort-Object Name |
    ForEach-Object {
        $hash = (Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLower()
        "$hash`t$($_.Name)"
    }
