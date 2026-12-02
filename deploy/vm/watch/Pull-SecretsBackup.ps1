# Collects the newest encrypted secrets archive from the VM (P0-20).
#
# The SSH key used here can only list, read and acknowledge those archives
# (pull-gate.sh). The archives stay encrypted on this machine; decrypting needs
# the private key, which this script never touches.
#
# Exit status is non-zero when nothing verified could be collected, or when the
# newest archive on the VM is older than -MaxAgeHours.
[CmdletBinding()]
param(
    [string]$HostName = '10.1.200.13',
    [string]$User = 'infra',
    [string]$KeyFile = (Join-Path $HOME '.ssh\zed_auth_pull'),
    [string]$Destination = (Join-Path $HOME 'ZedAuthBackups\staging'),
    [int]$Keep = 30,
    [int]$MaxAgeHours = 36
)

$ErrorActionPreference = 'Stop'
New-Item -ItemType Directory -Force $Destination | Out-Null
$log = Join-Path $Destination 'pull.log'
function Write-Log([string]$Text) { "$(Get-Date -Format o) $Text" | Add-Content -Path $log }

# Start-Process hands the file to ssh as its output handle, so archive bytes are
# not re-encoded by PowerShell.
function Invoke-Gate([string]$Request, [string]$OutFile) {
    $errFile = "$OutFile.err"
    $arguments = @(
        '-i', "`"$KeyFile`"", '-o', 'IdentitiesOnly=yes', '-o', 'BatchMode=yes',
        '-o', 'StrictHostKeyChecking=yes', '-o', 'ConnectTimeout=20',
        "$User@$HostName", "`"$Request`""
    )
    $process = Start-Process -FilePath 'ssh.exe' -ArgumentList $arguments -NoNewWindow -Wait -PassThru `
        -RedirectStandardOutput $OutFile -RedirectStandardError $errFile
    $detail = (Get-Content -Raw -Path $errFile -ErrorAction SilentlyContinue)
    Remove-Item -Force $errFile -ErrorAction SilentlyContinue
    if ($process.ExitCode -ne 0) { throw "ssh '$($Request.Split(' ')[0])' failed ($($process.ExitCode)): $detail" }
}

try {
    $reply = Join-Path $Destination '.reply'
    Invoke-Gate 'latest' $reply
    $line = (Get-Content -Path $reply -TotalCount 1)
    Remove-Item -Force $reply
    if ($line -notmatch '^([a-z]+-(\d{8}T\d{6}Z)\.tar\.cms) ([0-9a-f]{64})$') { throw "unexpected reply: $line" }
    $name = $Matches[1]
    $taken = $Matches[2]
    $sum = $Matches[3]

    $target = Join-Path $Destination $name
    if (-not (Test-Path $target) -or (Get-FileHash -Algorithm SHA256 $target).Hash -ne $sum) {
        $part = "$target.part"
        Invoke-Gate "get $name" $part
        if ((Get-FileHash -Algorithm SHA256 $part).Hash -ne $sum) { throw "$name arrived corrupted" }
        Move-Item -Force $part $target
        Write-Log "collected $name"
    }

    $ack = Join-Path $Destination '.ack'
    Invoke-Gate "ack $name $sum" $ack
    Remove-Item -Force $ack

    Get-ChildItem -Path $Destination -Filter '*.tar.cms' | Sort-Object Name -Descending |
        Select-Object -Skip $Keep | Remove-Item -Force

    $when = [datetime]::ParseExact($taken, "yyyyMMdd'T'HHmmss'Z'", [cultureinfo]::InvariantCulture,
        [System.Globalization.DateTimeStyles]'AssumeUniversal, AdjustToUniversal')
    $age = ([datetime]::UtcNow - $when).TotalHours
    if ($age -gt $MaxAgeHours) { throw "the newest archive on the VM is $([int]$age) hours old" }

    Write-Log "ok $name"
    "ok $name"
}
catch {
    Write-Log "FAILED $($_.Exception.Message)"
    Write-Error $_.Exception.Message -ErrorAction Continue
    exit 1
}
