# SK Thunder screenshot: 5 second baad screen ki tasveer clipboard me copy, phir app band.
# Istemaal: pehle SK Thunder me jo dikhana hai wo kholo (Disasm ya ? drawer),
# phir ye script chalao aur chat me Ctrl+V paste kar do.
Add-Type -AssemblyName System.Windows.Forms
Add-Type -AssemblyName System.Drawing
Write-Host "5 second me screenshot hoga - SK Thunder samne rakho..."
Start-Sleep -Seconds 5
$bounds = [System.Windows.Forms.Screen]::PrimaryScreen.Bounds
$bmp = New-Object System.Drawing.Bitmap $bounds.Width, $bounds.Height
$g = [System.Drawing.Graphics]::FromImage($bmp)
$g.CopyFromScreen($bounds.Location, [System.Drawing.Point]::Empty, $bounds.Size)
$g.Dispose()
[System.Windows.Forms.Clipboard]::SetImage($bmp)
$bmp.Dispose()
Write-Host "Screenshot clipboard me copy ho gaya - chat me Ctrl+V paste karo."
# SK Thunder band karo
Get-Process -Name "SK-Thunder","skthunder" -ErrorAction SilentlyContinue | Stop-Process -Force
Write-Host "SK Thunder band ho gaya."
