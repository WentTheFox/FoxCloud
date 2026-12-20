<#
.SYNOPSIS
  Verifies the FoxCloud Windows installer on a clean CI user.

.DESCRIPTION
  Installs the release installer silently, checks the installed binaries
  against the built payload, Apps & features metadata, Start menu shortcuts,
  daemon scheduled task and tray Run entry, reinstalls over the existing
  install, then uninstalls and checks that the installed files and registry
  entries are gone while %LOCALAPPDATA%\FoxCloud and %APPDATA%\FoxCloud user
  data are preserved.

  It refuses to run when FoxCloud is already installed so it cannot overwrite
  a developer's installation.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [string]$Installer,

    [Parameter(Mandatory = $true)]
    [string]$Version,

    [Parameter(Mandatory = $true)]
    [string]$PayloadDir
)

$ErrorActionPreference = 'Stop'

function Assert {
    param([bool]$Condition, [string]$Message)
    if (-not $Condition) { throw "ASSERT FAILED: $Message" }
    Write-Host "PASS: $Message"
}

function Get-Sha256 {
    param([string]$Path)
    (Get-FileHash -LiteralPath $Path -Algorithm SHA256).Hash
}

function New-Sentinel {
    param([string]$Directory)
    $createdDir = -not (Test-Path -LiteralPath $Directory)
    New-Item -ItemType Directory -Force -Path $Directory | Out-Null
    $path = Join-Path $Directory ("verify-installer-" + [guid]::NewGuid().ToString('N') + '.sentinel')
    Set-Content -LiteralPath $path -Value 'keep me' -Encoding ascii
    return [pscustomobject]@{
        Directory  = $Directory
        CreatedDir = $createdDir
        Path       = $path
        Hash       = (Get-Sha256 $path)
    }
}

$installDir = Join-Path $env:LOCALAPPDATA 'FoxCloud\bin'
$localDataDir = Join-Path $env:LOCALAPPDATA 'FoxCloud'
$roamingDataDir = Join-Path $env:APPDATA 'FoxCloud'
$uninst = Join-Path $installDir 'unins000.exe'
$runKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'
$arpKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\{7DC98A03-8736-481F-9E09-EA97F87EAC34}_is1'
$menuDir = Join-Path ([Environment]::GetFolderPath('Programs')) 'FoxCloud'
$taskName = 'FoxCloud daemon'
$shell = New-Object -ComObject WScript.Shell

function Test-Shortcut {
    param([string]$Path, [string]$Target)
    if (-not (Test-Path -LiteralPath $Path)) { return $false }
    return ($shell.CreateShortcut($Path).TargetPath -eq $Target)
}

Assert (Test-Path -LiteralPath $Installer) "installer exists: $Installer"
Assert (Test-Path -LiteralPath $PayloadDir) "payload directory exists: $PayloadDir"
if (Test-Path -LiteralPath $arpKey) { throw 'FoxCloud is already installed (ARP entry exists); uninstall it before verifying the installer.' }
if (Test-Path -LiteralPath $installDir) { throw 'FoxCloud install directory already exists; remove it before verifying the installer.' }
if (Test-Path -LiteralPath $menuDir) { throw 'FoxCloud Start menu folder already exists; remove the existing install before verifying the installer.' }
if (Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue) {
    throw "scheduled task $taskName already exists; remove it before verifying the installer."
}
if ($null -ne (Get-ItemProperty -Path $runKey -Name 'FoxCloud tray' -ErrorAction SilentlyContinue)) {
    throw 'FoxCloud tray Run entry already exists; remove the existing install before verifying the installer.'
}
if (@(Get-Process -Name foxcloudd, foxcloud-tray, foxcloud -ErrorAction SilentlyContinue).Count -gt 0) {
    throw 'FoxCloud is running; stop it before verifying the installer.'
}

$localSentinel = New-Sentinel $localDataDir
$roamingSentinel = New-Sentinel $roamingDataDir
$sentinelList = @($localSentinel, $roamingSentinel)

$logDir = if ($env:RUNNER_TEMP) { $env:RUNNER_TEMP } else { $env:TEMP }
$installLog = Join-Path $logDir ("foxcloud-install-" + [guid]::NewGuid().ToString('N') + '.log')
$uninstallLog = Join-Path $logDir ("foxcloud-uninstall-" + [guid]::NewGuid().ToString('N') + '.log')
$installed = $false

function Invoke-Installer {
    param([string]$LogPath)
    $p = Start-Process -FilePath $Installer `
        -ArgumentList '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/LOG=$LogPath" `
        -Wait -PassThru
    return $p.ExitCode
}

function Assert-InstalledState {
    foreach ($name in @('foxcloud.exe', 'foxcloudd.exe', 'foxcloud-tray.exe', 'foxcloud-popup.ps1')) {
        Assert (Test-Path -LiteralPath (Join-Path $installDir $name)) "installed $name exists"
        Assert ((Get-Sha256 (Join-Path $installDir $name)) -eq (Get-Sha256 (Join-Path $PayloadDir $name))) "installed $name matches the built payload"
    }
    foreach ($name in @('README.md', 'LICENSE', 'config.example.toml')) {
        Assert (Test-Path -LiteralPath (Join-Path $installDir "docs\$name")) "docs/$name installed"
        Assert ((Get-Sha256 (Join-Path $installDir "docs\$name")) -eq (Get-Sha256 (Join-Path $PayloadDir $name))) "docs/$name matches the built payload"
    }
    $payloadIcons = @(Get-ChildItem -LiteralPath (Join-Path $PayloadDir 'icons') -File -Filter '*.png')
    $installedIcons = @(Get-ChildItem -LiteralPath (Join-Path $installDir 'icons') -File -Filter '*.png')
    Assert ($payloadIcons.Count -gt 0 -and $installedIcons.Count -eq $payloadIcons.Count) 'all tray icons installed'
    foreach ($icon in $payloadIcons) {
        Assert ((Get-Sha256 (Join-Path $installDir "icons\$($icon.Name)")) -eq (Get-Sha256 $icon.FullName)) "icon $($icon.Name) matches payload"
    }
    Assert (Test-Path -LiteralPath $uninst) 'uninstaller installed'

    $arp = Get-ItemProperty -Path $arpKey -ErrorAction SilentlyContinue
    Assert ($null -ne $arp) 'Apps & features entry exists'
    Assert ($arp.DisplayName -eq "FoxCloud $Version") "DisplayName is FoxCloud $Version (got $($arp.DisplayName))"
    Assert ($arp.DisplayVersion -eq $Version) "DisplayVersion is $Version (got $($arp.DisplayVersion))"
    Assert ($arp.Publisher -eq 'WentTheFox') "Publisher is WentTheFox (got $($arp.Publisher))"
    Assert ($arp.PSChildName -eq '{7DC98A03-8736-481F-9E09-EA97F87EAC34}_is1') 'ARP product code matches the installer AppId'
    Assert ($arp.UninstallString -eq "`"$uninst`"") 'UninstallString points at the installed uninstaller'

    $task = Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
    Assert ($null -ne $task) 'FoxCloud daemon scheduled task exists'
    Assert ($task.Actions[0].Execute -eq (Join-Path $installDir 'foxcloudd.exe')) 'daemon task runs the installed foxcloudd.exe'
    Assert ($task.Actions[0].Arguments -like "*foxcloudd.log*") 'daemon task logs to the FoxCloud data directory'

    $runValue = (Get-ItemProperty -Path $runKey -Name 'FoxCloud tray').'FoxCloud tray'
    Assert ($runValue -eq "`"$(Join-Path $installDir 'foxcloud-tray.exe')`"") "tray Run entry points at the installed tray (got $runValue)"

    Assert (Test-Shortcut (Join-Path $menuDir 'FoxCloud.lnk') (Join-Path $installDir 'foxcloud-tray.exe')) 'Start menu FoxCloud shortcut targets the installed tray'
    Assert (Test-Shortcut (Join-Path $menuDir 'Uninstall FoxCloud.lnk') $uninst) 'Start menu uninstall shortcut targets the installed uninstaller'
    Assert (@(Get-Process -Name foxcloudd, foxcloud-tray, foxcloud -ErrorAction SilentlyContinue).Count -eq 0) 'silent install did not start FoxCloud processes'
    foreach ($s in $sentinelList) {
        Assert (Test-Path -LiteralPath $s.Path) "user data location preserved: $($s.Directory)"
        Assert ((Get-Sha256 $s.Path) -eq $s.Hash) "user data unchanged: $($s.Directory)"
    }
}

try {
    $code = Invoke-Installer $installLog
    $installed = $true
    Assert ($code -eq 0) "silent install exit code 0 (got $code)"
    Assert-InstalledState

    $code = Invoke-Installer $installLog
    Assert ($code -eq 0) "reinstall over existing exit code 0 (got $code)"
    Assert-InstalledState

    $p = Start-Process -FilePath $uninst `
        -ArgumentList '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART', "/LOG=$uninstallLog" `
        -Wait -PassThru
    Assert ($p.ExitCode -eq 0) "silent uninstall exit code 0 (got $($p.ExitCode))"
    $installed = $false

    $leftovers = @(Get-ChildItem -LiteralPath $installDir -Recurse -Force -ErrorAction SilentlyContinue)
    Assert ($leftovers.Count -eq 0) 'installed files removed by uninstall'
    Assert (-not (Test-Path -LiteralPath $arpKey)) 'Apps & features entry removed by uninstall'
    Assert ($null -eq (Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue)) 'daemon scheduled task removed by uninstall'
    Assert ($null -eq (Get-ItemProperty -Path $runKey -Name 'FoxCloud tray' -ErrorAction SilentlyContinue)) 'tray Run entry removed by uninstall'
    Assert (-not (Test-Path -LiteralPath $menuDir)) 'Start menu folder removed by uninstall'
    Assert (@(Get-Process -Name foxcloudd, foxcloud-tray, foxcloud -ErrorAction SilentlyContinue).Count -eq 0) 'uninstall left no FoxCloud processes'
    foreach ($s in $sentinelList) {
        Assert (Test-Path -LiteralPath $s.Path) "user data location preserved after uninstall: $($s.Directory)"
        Assert ((Get-Sha256 $s.Path) -eq $s.Hash) "user data unchanged after uninstall: $($s.Directory)"
    }
    Write-Host "FoxCloud $Version installer verified."
} finally {
    if ($installed -or (Test-Path -LiteralPath $uninst)) {
        if (Test-Path -LiteralPath $uninst) {
            Start-Process -FilePath $uninst -ArgumentList '/VERYSILENT', '/SUPPRESSMSGBOXES', '/NORESTART' -Wait | Out-Null
        }
        Get-Process -Name foxcloudd, foxcloud-tray, foxcloud -ErrorAction SilentlyContinue |
            Where-Object { -not $_.Path -or $_.Path -like "$installDir*" } |
            Stop-Process -Force -ErrorAction SilentlyContinue
        if (Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue) {
            Unregister-ScheduledTask -TaskName $taskName -Confirm:$false -ErrorAction SilentlyContinue
        }
        if (Test-Path -LiteralPath $installDir) { Remove-Item -LiteralPath $installDir -Recurse -Force -ErrorAction SilentlyContinue }
        if (Test-Path -LiteralPath $arpKey) { Remove-Item -LiteralPath $arpKey -Recurse -Force -ErrorAction SilentlyContinue }
        Remove-ItemProperty -Path $runKey -Name 'FoxCloud tray' -ErrorAction SilentlyContinue
        if (Test-Path -LiteralPath $menuDir) { Remove-Item -LiteralPath $menuDir -Recurse -Force -ErrorAction SilentlyContinue }
    }
    foreach ($s in $sentinelList) {
        if ($s -and (Test-Path -LiteralPath $s.Path)) { Remove-Item -LiteralPath $s.Path -Force -ErrorAction SilentlyContinue }
        if ($s.CreatedDir -and (Test-Path -LiteralPath $s.Directory) -and -not (Get-ChildItem -LiteralPath $s.Directory -Force -ErrorAction SilentlyContinue)) {
            Remove-Item -LiteralPath $s.Directory -Force -ErrorAction SilentlyContinue
        }
    }
    if (Test-Path -LiteralPath $installLog) { Remove-Item -LiteralPath $installLog -Force -ErrorAction SilentlyContinue }
    if (Test-Path -LiteralPath $uninstallLog) { Remove-Item -LiteralPath $uninstallLog -Force -ErrorAction SilentlyContinue }
}
