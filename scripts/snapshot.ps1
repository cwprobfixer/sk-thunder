param([string]$Label = "manual")
$ErrorActionPreference = "Stop"
$admin = ([Security.Principal.WindowsPrincipal][Security.Principal.WindowsIdentity]::GetCurrent()).IsInRole([Security.Principal.WindowsBuiltInRole]::Administrator)
if (-not $admin) { throw "Admin PowerShell chahiye (VSS ke liye). Start > PowerShell > Run as administrator" }
New-Item -ItemType Directory -Force .\incoming | Out-Null
$stamp = Get-Date -Format "yyyyMMdd-HHmmss"
"--- storage health ---" | Write-Host
Get-PhysicalDisk | Select-Object FriendlyName, MediaType, HealthStatus, OperationalStatus | Format-Table | Out-String | Write-Host
$vol = "E:\"
$res = ([wmiclass]"root\cimv2:Win32_ShadowCopy").Create($vol, "ClientAccessible")
if ($res.ReturnValue -ne 0) { throw ("Shadow copy fail, code " + $res.ReturnValue) }
$sc = Get-WmiObject -Class Win32_ShadowCopy | Where-Object { $_.ID -eq $res.ShadowID }
("$stamp`t$Label`t" + $res.ShadowID + "`t" + $sc.DeviceObject) | Add-Content .\incoming\snapshots.log
"SNAPSHOT OK: " + $res.ShadowID

