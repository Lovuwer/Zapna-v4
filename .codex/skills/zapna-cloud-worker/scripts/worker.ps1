[CmdletBinding()]
param(
    [Parameter(Mandatory, Position = 0)]
    [ValidateSet(
        'status',
        'start',
        'stop',
        'run',
        'submit',
        'job-status',
        'job-logs',
        'job-wait',
        'job-cancel',
        'self-test'
    )]
    [string]$Action,

    [Parameter()]
    [string]$RemoteCommand,

    [Parameter()]
    [string]$JobId,

    [Parameter()]
    [string]$TreeSha,

    [Parameter()]
    [string]$WorkerImage = 'unknown',

    [Parameter()]
    [string]$FixtureDigest = 'none',

    [Parameter()]
    [ValidateRange(1, 5000)]
    [int]$Lines = 200,

    [Parameter()]
    [ValidateRange(1, 86400)]
    [int]$TimeoutSeconds = 3600,

    [Parameter()]
    [ValidateRange(1, 60)]
    [int]$PollSeconds = 5
)

$ErrorActionPreference = 'Stop'
$Project = 'project-af259118-12be-4c1f-ad9'
$Zone = 'asia-south1-a'
$Instance = 'zapna-v2-029-test'
$RepositoryRoot = (Resolve-Path (Join-Path $PSScriptRoot '..\..\..\..')).Path
$JobCli = Join-Path $RepositoryRoot 'tools\execution-capsules\src\worker-job-cli.mjs'

function Invoke-Gcloud {
    param([string[]]$Arguments)

    $output = & gcloud @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "gcloud failed with exit code $LASTEXITCODE"
    }
    $output
}

function Get-WorkerStatus {
    (Invoke-Gcloud @(
        'compute', 'instances', 'describe', $Instance,
        "--project=$Project",
        "--zone=$Zone",
        '--format=value(status)'
    )).Trim()
}

function Invoke-Remote {
    param([Parameter(Mandatory)][string]$Command)

    $flagsFile = New-TemporaryFile
    try {
        $json = @{ '--command' = $Command } | ConvertTo-Json -Compress
        [IO.File]::WriteAllText(
            $flagsFile.FullName,
            $json,
            [Text.UTF8Encoding]::new($false)
        )
        Invoke-Gcloud @(
            'compute', 'ssh', $Instance,
            "--project=$Project",
            "--zone=$Zone",
            '--tunnel-through-iap',
            '--quiet',
            "--flags-file=$($flagsFile.FullName)"
        )
    }
    finally {
        Remove-Item -LiteralPath $flagsFile.FullName -Force -ErrorAction SilentlyContinue
    }
}

function Invoke-JobCli {
    param([Parameter(Mandatory)][string[]]$Arguments)

    $output = & node $JobCli @Arguments
    if ($LASTEXITCODE -ne 0) {
        throw "worker job CLI failed with exit code $LASTEXITCODE"
    }
    (($output -join "`n") -replace "`r", '')
}

function Assert-JobId {
    if ($JobId -notmatch '^job-\d{8}T\d{9}Z-[0-9a-f]{8}$') {
        throw 'A valid -JobId is required.'
    }
}

function Get-JobStatusJson {
    Assert-JobId
    $command = Invoke-JobCli @('status-command', '--job-id', $JobId)
    $raw = (Invoke-Remote -Command $command) -join [Environment]::NewLine
    $raw.Trim()
}

switch ($Action) {
    'status' {
        Get-WorkerStatus
    }
    'start' {
        # Only the execution-wave owner may start or stop the shared worker.
        if ((Get-WorkerStatus) -ne 'RUNNING') {
            Invoke-Gcloud @(
                'compute', 'instances', 'start', $Instance,
                "--project=$Project",
                "--zone=$Zone",
                '--quiet'
            )
        }
        Get-WorkerStatus
    }
    'stop' {
        # Only the execution-wave owner may start or stop the shared worker.
        if ((Get-WorkerStatus) -eq 'RUNNING') {
            Invoke-Gcloud @(
                'compute', 'instances', 'stop', $Instance,
                "--project=$Project",
                "--zone=$Zone",
                '--quiet'
            )
        }
        Get-WorkerStatus
    }
    'run' {
        if ([string]::IsNullOrWhiteSpace($RemoteCommand)) {
            throw 'run requires -RemoteCommand'
        }
        Invoke-Remote -Command $RemoteCommand
    }
    'submit' {
        if ([string]::IsNullOrWhiteSpace($RemoteCommand)) {
            throw 'submit requires -RemoteCommand'
        }
        if ([string]::IsNullOrWhiteSpace($TreeSha)) {
            $TreeSha = (& git -C $RepositoryRoot rev-parse HEAD).Trim()
            if ($LASTEXITCODE -ne 0) {
                throw 'Unable to resolve repository HEAD for -TreeSha.'
            }
        }
        $commandBase64 = [Convert]::ToBase64String(
            [Text.Encoding]::UTF8.GetBytes($RemoteCommand)
        )
        $prepared = Invoke-JobCli @(
            'prepare',
            '--command-base64', $commandBase64,
            '--tree-sha', $TreeSha,
            '--worker-image', $WorkerImage,
            '--fixture-digest', $FixtureDigest
        ) | ConvertFrom-Json
        Invoke-Remote -Command $prepared.remote_command
    }
    'job-status' {
        Get-JobStatusJson
    }
    'job-logs' {
        Assert-JobId
        $command = Invoke-JobCli @(
            'logs-command',
            '--job-id', $JobId,
            '--lines', $Lines.ToString([Globalization.CultureInfo]::InvariantCulture)
        )
        Invoke-Remote -Command $command
    }
    'job-cancel' {
        Assert-JobId
        $command = Invoke-JobCli @('cancel-command', '--job-id', $JobId)
        Invoke-Remote -Command $command
    }
    'job-wait' {
        Assert-JobId
        $deadline = [DateTimeOffset]::UtcNow.AddSeconds($TimeoutSeconds)
        while ([DateTimeOffset]::UtcNow -lt $deadline) {
            $raw = Get-JobStatusJson
            $status = $raw | ConvertFrom-Json
            if ($status.status -in @('passed', 'failed', 'cancelled', 'missing')) {
                $raw
                if ($status.status -eq 'failed') {
                    exit 1
                }
                if ($status.status -in @('cancelled', 'missing')) {
                    exit 2
                }
                exit 0
            }
            Start-Sleep -Seconds $PollSeconds
        }
        throw "Timed out waiting for worker job $JobId."
    }
    'self-test' {
        if (-not (Test-Path -LiteralPath $JobCli -PathType Leaf)) {
            throw "Worker job CLI is missing: $JobCli"
        }
        @{
            schema_version = 'worker-wrapper-self-test.v1'
            status = 'pass'
            project = $Project
            zone = $Zone
            instance = $Instance
        } | ConvertTo-Json
    }
}
