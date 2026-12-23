#!/bin/bash
# SK Thunder by Sajid Khan v1.1 build
set -e
cd "$(dirname "$0")"
GO=${GO:-$HOME/workspace/toolchain/go/bin/go}
export GOOS=windows GOARCH=amd64 CGO_ENABLED=0
mkdir -p dist
GVI=$(command -v goversioninfo || true)
[ -z "$GVI" ] && [ -x /tmp/gobin/goversioninfo ] && GVI=/tmp/gobin/goversioninfo
gen_res() {
  if [ -n "$GVI" ]; then
    echo '{}' > /tmp/skthunder-vi.json
    "$GVI" -64 -icon "$PWD/assets/logo.ico" -company "CW ProbFixer" \
      -description "$2 v1.1 - Developer Sajid Ali Khan Baloch" \
      -product-name "SK Thunder by Sajid Khan" -file-version "1.1.0.0" -product-version "1.1.0" \
      -original-name "$3" -internal-name "$2" \
      -copyright "CW ProbFixer - Sajid Ali Khan Baloch" -propagate-ver-strings \
      -o "$1/resource.syso" /tmp/skthunder-vi.json
  else
    echo "WARNING: goversioninfo nahi, bina icon resource ke banega"
  fi
}
gen_res cmd/skthunder "SK Thunder" "SK-Thunder.exe"
$GO build -ldflags "-H windowsgui -s -w" -o dist/SK-Thunder.exe ./cmd/skthunder
$GO build -ldflags "-s -w" -o dist/SK-Thunder-Demo.exe ./demo
rm -f cmd/skthunder/resource.syso
STUDIO=$HOME/workspace/cw-dev-builders
cp "$STUDIO/installer/payload.zip" /tmp/skthunder-payload-backup.zip
restore() { cp /tmp/skthunder-payload-backup.zip "$STUDIO/installer/payload.zip"; rm -f "$STUDIO/installer/resource.syso"; }
trap restore EXIT
python3 - <<'PY'
import zipfile, json
with zipfile.ZipFile('/home/hatch/workspace/cw-dev-builders/installer/payload.zip','w',zipfile.ZIP_DEFLATED) as z:
    z.write('dist/SK-Thunder.exe','SK-Thunder.exe')
    z.write('assets/logo.ico','logo.ico')
    z.write('dist/SK-Thunder-Demo.exe','SK-Thunder-Demo.exe')
    z.write('packs/dummy/pack.json','packs/dummy/pack.json')
    z.write('README.md','README.md')
    z.writestr('install.json', json.dumps({
        "appName":"SK Thunder by Sajid Khan","exeName":"SK-Thunder.exe","version":"1.1",
        "publisher":"CW ProbFixer - Founder Sajid Ali Khan Baloch","admin":True}))
PY
if [ -n "$GVI" ]; then
  echo '{}' > /tmp/skthunder-vi.json
  "$GVI" -64 -icon "$PWD/assets/logo.ico" -company "CW ProbFixer" \
    -description "SK Thunder Setup v1.1 - Developer Sajid Ali Khan Baloch" \
    -product-name "SK Thunder by Sajid Khan" -file-version "1.1.0.0" -product-version "1.1.0" \
    -original-name "SK-Thunder-v1.1-Setup.exe" -internal-name "SK Thunder Setup" \
    -copyright "CW ProbFixer - Sajid Ali Khan Baloch" -propagate-ver-strings \
    -o "$STUDIO/installer/resource.syso" /tmp/skthunder-vi.json
fi
(cd "$STUDIO" && $GO build -ldflags "-H windowsgui -s -w" -o "$OLDPWD/dist/SK-Thunder-v1.1-Setup.exe" ./installer)
restore
trap - EXIT
ls -lh dist/
