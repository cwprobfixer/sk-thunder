param([Parameter(Mandatory=$true)][string]$Bundle)
$ErrorActionPreference = "Stop"
if (-not (Test-Path $Bundle)) { throw "Bundle nahi mila: $Bundle" }
git bundle verify $Bundle
if ($LASTEXITCODE -ne 0) { throw "Bundle verify fail" }
git fetch $Bundle "HEAD:refs/heads/import-tmp"
if ($LASTEXITCODE -ne 0) { throw "Fetch fail" }
$head = git rev-parse HEAD
git merge-base --is-ancestor $head import-tmp
if ($LASTEXITCODE -ne 0) {
  git merge-base --is-ancestor import-tmp $head
  if ($LASTEXITCODE -eq 0) {
    git branch -D import-tmp | Out-Null
    Write-Host "Kuch naya nahi - bundle pehle se merge hai. HEAD:" (git rev-parse --short HEAD)
    exit 0
  }
  throw "Ancestry fail - bundle hamari HEAD ke upar nahi bana"
}
$msg = git log -1 --pretty=%s import-tmp
git merge --no-ff import-tmp -m "import: $msg"
if ($LASTEXITCODE -ne 0) { git merge --abort; throw "Merge conflict - ruk gaya, resolve karo" }
go build ./...
if ($LASTEXITCODE -ne 0) { throw "Build fail" }
go vet ./...
if ($LASTEXITCODE -ne 0) { throw "Vet fail" }
go test ./...
if ($LASTEXITCODE -ne 0) { throw "Test fail" }
git push
if ($LASTEXITCODE -ne 0) { throw "Push fail" }
git branch -d import-tmp
Write-Host ""
Write-Host "OK - merge + push ho gaya:" (git rev-parse --short HEAD)
