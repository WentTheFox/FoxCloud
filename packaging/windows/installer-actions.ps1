<#
.SYNOPSIS
  Registers or removes FoxCloud's logon task and tray autostart for the Windows installer.

.DESCRIPTION
  Called by the Inno Setup installer:
  - stop:      before files are overwritten (an upgrade or a manual install already running).
  - install:   after files are installed; registers the logon task and tray Run entry.
  - uninstall: before the uninstaller removes the files; stops the processes and unregisters
               the task and Run entry. State, config and logs are left in place.

  This mirrors install.ps1, without copying files: the installer owns the files and its
  uninstaller removes them.
#>
[CmdletBinding()]
param(
    [Parameter(Mandatory = $true)]
    [ValidateSet('stop', 'install', 'uninstall')]
    [string]$Action,
    [string]$InstallDir = (Join-Path $env:LOCALAPPDATA 'FoxCloud\bin'),
    [TimeSpan]$LogonDelay = (New-TimeSpan -Seconds 60)
)
$ErrorActionPreference = 'Stop'
$taskName = 'FoxCloud daemon'
$logFile = Join-Path $env:LOCALAPPDATA 'FoxCloud\foxcloudd.log'
$runKey = 'HKCU:\Software\Microsoft\Windows\CurrentVersion\Run'

function Stop-FoxCloud {
    if (Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue) {
        Stop-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue
    }
    $prefix = Join-Path $InstallDir ''
    # The task may not own the daemon (started by hand, or still shutting down),
    # and the tray's popup keeps foxcloud.exe running; stop every copy from the
    # install directory and wait for it to let go of its file.
    $p = @(Get-Process foxcloudd, foxcloud, foxcloud-tray -ErrorAction SilentlyContinue |
        Where-Object { -not $_.Path -or $_.Path -like "$prefix*" })
    $p | Stop-Process -Force -ErrorAction SilentlyContinue
    $p | Wait-Process -Timeout 10 -ErrorAction SilentlyContinue
}

function Register-FoxCloud {
    $exe = Join-Path $InstallDir 'foxcloudd.exe'
    $action = New-ScheduledTaskAction -Execute $exe -Argument "-logfile `"$logFile`""
    $trigger = New-ScheduledTaskTrigger -AtLogOn -User "$env:USERDOMAIN\$env:USERNAME"
    $trigger.Delay = [Xml.XmlConvert]::ToString($LogonDelay)
    $settings = New-ScheduledTaskSettingsSet -AllowStartIfOnBatteries -DontStopIfGoingOnBatteries `
        -StartWhenAvailable -ExecutionTimeLimit ([TimeSpan]::Zero) `
        -RestartCount 3 -RestartInterval (New-TimeSpan -Minutes 1) -MultipleInstances IgnoreNew
    # Interactive: runs in the user's session, with access to their credential store.
    $principal = New-ScheduledTaskPrincipal -UserId "$env:USERDOMAIN\$env:USERNAME" -LogonType Interactive -RunLevel Limited
    Register-ScheduledTask -TaskName $taskName -Action $action -Trigger $trigger `
        -Settings $settings -Principal $principal -Force | Out-Null

    # The tray starts with the user's session through the Run key (no admin needed).
    $installedTray = Join-Path $InstallDir 'foxcloud-tray.exe'
    if (Test-Path $installedTray) {
        if (-not (Test-Path $runKey)) { New-Item -Path $runKey -Force | Out-Null }
        Set-ItemProperty $runKey -Name 'FoxCloud tray' -Value "`"$installedTray`""
    }
}

switch ($Action) {
    'stop' {
        Stop-FoxCloud
    }
    'install' {
        Stop-FoxCloud
        Register-FoxCloud
    }
    'uninstall' {
        Stop-FoxCloud
        if (Get-ScheduledTask -TaskName $taskName -ErrorAction SilentlyContinue) {
            Unregister-ScheduledTask -TaskName $taskName -Confirm:$false
        }
        Remove-ItemProperty $runKey -Name 'FoxCloud tray' -ErrorAction SilentlyContinue
    }
}
