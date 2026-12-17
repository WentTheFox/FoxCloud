package daemon

import (
	"os/exec"
	"strings"
	"syscall"
)

// startingScript prints "starting" when the daemon is on its way up: its
// process exists but is not listening yet, the scheduled task is running, or
// this logon is still inside the task's logon delay and the task has not run
// since the session began.
const startingScript = `
$ErrorActionPreference = 'Stop'
try {
  if (Get-Process foxcloudd -ErrorAction SilentlyContinue) { 'starting'; return }
  $t = Get-ScheduledTask -TaskName 'FoxCloud daemon'
  if ($t.State -eq 'Running') { 'starting'; return }
  $trig = $t.Triggers | Where-Object { $_.CimClass.CimClassName -eq 'MSFT_TaskLogonTrigger' } | Select-Object -First 1
  if (-not $trig) { return }
  $delay = if ($trig.Delay) { [Xml.XmlConvert]::ToTimeSpan($trig.Delay) } else { [TimeSpan]::Zero }
  $session = (Get-Process explorer -ErrorAction Stop | Sort-Object StartTime | Select-Object -First 1).StartTime
  $info = $t | Get-ScheduledTaskInfo
  if ((Get-Date) -lt $session + $delay + [TimeSpan]::FromSeconds(30) -and $info.LastRunTime -lt $session) { 'starting' }
} catch { }
`

func platformStarting() bool {
	cmd := exec.Command("powershell.exe", "-NoProfile", "-NonInteractive", "-Command", startingScript)
	cmd.SysProcAttr = &syscall.SysProcAttr{HideWindow: true}
	out, err := cmd.Output()
	return err == nil && strings.TrimSpace(string(out)) == "starting"
}
