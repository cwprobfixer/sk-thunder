$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
if (-not ("SKV" -as [type])) { Add-Type @"
using System;
using System.Runtime.InteropServices;
public class SKV {
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
}
"@ }
go build -o out\skthunder.exe .\cmd\skthunder
if ($LASTEXITCODE -ne 0) { throw "build fail" }
$p = Start-Process .\out\skthunder.exe -ArgumentList "-parse","-file","D:\SKThunder\out\skthunder.exe","-pane","disasm","-help" -PassThru
Start-Sleep -Seconds 5
$p.Refresh()
$h = $p.MainWindowHandle
[void][SKV]::ShowWindow($h, 9)
[void][SKV]::SetForegroundWindow($h)
Start-Sleep -Milliseconds 800
$r = New-Object SKV+RECT
[void][SKV]::GetWindowRect($h, [ref]$r)
$bmp = New-Object System.Drawing.Bitmap ($r.R - $r.L), ($r.B - $r.T)
$g = [System.Drawing.Graphics]::FromImage($bmp)
$g.CopyFromScreen($r.L, $r.T, 0, 0, $bmp.Size)
if (-not (Test-Path .\shots)) { New-Item -ItemType Directory .\shots | Out-Null }
$path = (Resolve-Path .\shots).Path + "\p2.png"
$bmp.Save($path, [System.Drawing.Imaging.ImageFormat]::Png)
$g.Dispose(); $bmp.Dispose()
$list = New-Object System.Collections.Specialized.StringCollection
$list.Add($path)
[System.Windows.Forms.Clipboard]::SetFileDropList($list)
$p.CloseMainWindow() | Out-Null
Start-Sleep -Seconds 2
if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
Write-Host "DONE - shot clipboard me hai, Ctrl+V karo"
