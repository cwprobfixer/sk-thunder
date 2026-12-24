$ErrorActionPreference = "Stop"
Add-Type -AssemblyName System.Drawing
Add-Type -AssemblyName System.Windows.Forms
if (-not ("SKU" -as [type])) { Add-Type @"
using System;
using System.Text;
using System.Runtime.InteropServices;
public class SKU {
  [DllImport("user32.dll")] public static extern bool SetCursorPos(int x, int y);
  [DllImport("user32.dll")] public static extern void mouse_event(uint f, uint dx, uint dy, uint d, IntPtr e);
  [DllImport("user32.dll")] public static extern bool MoveWindow(IntPtr h, int x, int y, int w, int ht, bool repaint);
  [DllImport("user32.dll")] public static extern bool SetForegroundWindow(IntPtr h);
  [DllImport("user32.dll")] public static extern bool ShowWindow(IntPtr h, int c);
  [DllImport("user32.dll")] public static extern bool GetWindowRect(IntPtr h, out RECT r);
  [DllImport("user32.dll")] public static extern IntPtr GetForegroundWindow();
  [DllImport("user32.dll", CharSet=CharSet.Unicode)] public static extern int GetClassName(IntPtr h, StringBuilder s, int n);
  [StructLayout(LayoutKind.Sequential)] public struct RECT { public int L, T, R, B; }
}
"@ }
function Cls { $sb = New-Object System.Text.StringBuilder 128; [void][SKU]::GetClassName([SKU]::GetForegroundWindow(), $sb, 128); return $sb.ToString() }
function Shot($name) {
  Start-Sleep -Milliseconds 800
  $h = [SKU]::GetForegroundWindow()
  $r = New-Object SKU+RECT
  [void][SKU]::GetWindowRect($h, [ref]$r)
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
  [void][SKU]::SetCursorPos($x, $y)
  Start-Sleep -Milliseconds 200
  [SKU]::mouse_event(0x0002, 0, 0, 0, [IntPtr]::Zero)
  [SKU]::mouse_event(0x0004, 0, 0, 0, [IntPtr]::Zero)
}
go build -o out\skthunder.exe .\cmd\skthunder
if ($LASTEXITCODE -ne 0) { throw "build fail" }
$p = Start-Process .\out\skthunder.exe -ArgumentList "-parse" -PassThru
Start-Sleep -Seconds 3
$p.Refresh()
$h = $p.MainWindowHandle
[void][SKU]::ShowWindow($h, 9)
[void][SKU]::MoveWindow($h, 0, 0, 1600, 960, $true)
Start-Sleep -Milliseconds 800
$opened = $false
foreach ($yy in 170,190,210,230,250,270,290,310) {
  [void][SKU]::SetForegroundWindow($h)
  Start-Sleep -Milliseconds 250
  Click 303 $yy
  Start-Sleep -Milliseconds 900
  if ((Cls) -eq "#32770") { $opened = $true; break }
}
if (-not $opened) { Shot "fail"; throw "file dialog nahi khula - shots\fail.png dekho" }
Start-Sleep -Milliseconds 500
[System.Windows.Forms.SendKeys]::SendWait("D:\SKThunder\out\skthunder.exe")
Start-Sleep -Milliseconds 600
[System.Windows.Forms.SendKeys]::SendWait("{ENTER}")
for ($i = 0; $i -lt 20; $i++) {
  Start-Sleep -Milliseconds 400
  if ((Cls) -ne "#32770") { break }
}
Start-Sleep -Seconds 6
Shot "loaded"
Click 700 335
Shot "disasm"
Click 1298 72
Shot "drawer"
$d = (Resolve-Path .\shots).Path
$list = New-Object System.Collections.Specialized.StringCollection
$list.Add($d + "\disasm.png")
$list.Add($d + "\drawer.png")
[System.Windows.Forms.Clipboard]::SetFileDropList($list)
$p.CloseMainWindow() | Out-Null
Start-Sleep -Seconds 2
if (-not $p.HasExited) { Stop-Process -Id $p.Id -Force }
Write-Host "DONE - dono images clipboard me hain, chat me Ctrl+V"
