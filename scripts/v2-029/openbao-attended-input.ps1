[CmdletBinding()]
param(
    [Parameter()]
    [ValidateRange(1, 10)]
    [int]$ShareCount = 3,

    [Parameter()]
    [ValidateSet('AttendedJson', 'SingleSecret')]
    [string]$Mode = 'AttendedJson',

    [Parameter()]
    [ValidateLength(1, 80)]
    [string]$Prompt = 'Bounded OpenBao secret'
)

Set-StrictMode -Version Latest
$ErrorActionPreference = 'Stop'

function Read-BoundedSecret {
    param([Parameter(Mandatory)][string]$Prompt)

    $secure = Read-Host -Prompt $Prompt -AsSecureString
    $pointer = [IntPtr]::Zero
    try {
        $pointer = [Runtime.InteropServices.Marshal]::SecureStringToBSTR($secure)
        $value = [Runtime.InteropServices.Marshal]::PtrToStringBSTR($pointer)
        if ($null -eq $value -or $value -notmatch '^[A-Za-z0-9._+/=:-]{16,4096}$') {
            throw 'Secret input does not match the bounded controller grammar.'
        }
        return $value
    }
    finally {
        if ($pointer -ne [IntPtr]::Zero) {
            [Runtime.InteropServices.Marshal]::ZeroFreeBSTR($pointer)
        }
        $secure.Dispose()
    }
}

$shares = [System.Collections.Generic.List[string]]::new($ShareCount)
$rootToken = $null
$json = $null
try {
    if ($Mode -eq 'SingleSecret') {
        $rootToken = Read-BoundedSecret -Prompt $Prompt
        [Console]::Out.Write($rootToken)
        return
    }
    for ($index = 1; $index -le $ShareCount; $index += 1) {
        $shares.Add((Read-BoundedSecret -Prompt "Unseal share $index of $ShareCount"))
    }
    $rootToken = Read-BoundedSecret -Prompt 'Ephemeral OpenBao root token'
    $json = @{
        unseal_shares = [string[]]$shares
        initial_root_token = $rootToken
    } | ConvertTo-Json -Compress -Depth 3
    if ([Text.Encoding]::UTF8.GetByteCount($json) -gt (64 * 1024)) {
        throw 'Attended input exceeds the 64 KiB controller limit.'
    }
    [Console]::Out.Write($json)
}
finally {
    for ($index = 0; $index -lt $shares.Count; $index += 1) {
        $shares[$index] = ''
    }
    $rootToken = $null
    $json = $null
}
