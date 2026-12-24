go build -o out\skthunder.exe .\cmd\skthunder
if ($LASTEXITCODE -ne 0) { throw "build fail" }
Start-Process .\out\skthunder.exe -ArgumentList "-parse"
