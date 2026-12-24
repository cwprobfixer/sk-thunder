$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
Add-Type @"
using System;
using System.Runtime.InteropServices;
public class U {
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, IntPtr e);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h, int x, int y, int w, int ht, bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
}
"@
function Shot($name) {
  Start-Sleep -Milliseconds 800
  $h = [U]::GetForegroundWindow()
  $r = New-Object U+RECT
  [void][U]::GetWindowRect($h, [ref]$r)
  $w = $r.R - $r.L; $ht = $r.B - $r.T
  if ($w -le 0 -or $ht -le 0) { throw "window nahi mili" }
  $bmp = New-Object System.Drawing.Bitmap $w, $ht
  $g = [System.Drawing.Graphics]::FromImage($bmp)
  $g.CopyFromScreen($r.L, $r.T, 0, 0, $bmp.Size)
  if (-not (Test-Path .\shots)) { New-Item -ItemType Directory .\shots | Out-Null }
  $bmp.Save((Resolve-Path .\shots).Path + "\$name.png", [System.Drawing.Imaging.ImageFormat]::Png)
  $g.Dispose(); $bmp.Dispose()
  Write-Host "shot:" $name
}
function Click($x, $y) {
  [void][U]::SetCursorPos($x, $y)
  Start-Sleep -Milliseconds 150
  [U]::mouse_event(0x0002, 0, 0, 0, [IntPtr]::Zero)
  [U]::mouse_event(0x0004, 0, 0, 0, [IntPtr]::Zero)
}
go build -o out\skthunder.exe .\cmd\skthunder
if ($LASTEXITCODE -ne 0) { throw "build fail" }
$p = Start-Process .\out\skthunder.exe -ArgumentList "-parse" -PassThru
Start-Sleep -Seconds 3
$p.Refresh()
$h = $p.MainWindowHandle
[void][U]::ShowWindow($h, 9)
[void][U]::MoveWindow($h, 0, 0, 1600, 960, $true)
[void][U]::SetForegroundWindow($h)
Start-Sleep -Seconds 1
[System.Windows.Forms.SendKeys]::SendWait("D:\SKThunder\out\skthunder.exe")
Start-Sleep -Milliseconds 400
[System.Windows.Forms.SendKeys]::SendWait("{ENTER}")
Start-Sleep -Seconds 5
Click 700 335
Shot "disasm"
Click 1298 72
Shot "drawer"
explorer.exe (Resolve-Path .\shots).Path
Write-Host "done - shots folder khul gaya"
