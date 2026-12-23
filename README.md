# SK Thunder by Sajid Khan v1.3

Apni hi binaries aur projects ka Windows workbench: **parho, build karo, chala kar test karo, report nikalo.**

Founder: Sajid Ali Khan Baloch · CW ProbFixer, Super Market Depalpur · WhatsApp: 03000241525

## Scope line (sab se ahem)

- Sirf Sajid ki **apni** binaries/projects.
- Koi MinHook, proxy DLL, TLS injector ya hook library **nahi**.
- Doosre software ko patch ya inject karne ka koi function **nahi**.
- Inspector aur Disasm/AOB sirf file **parhte** hain (read-only).
- Packs declarative hain (`pack.json`), koi DLL load/inject nahi hota.

## Language, toolchain, build, run

- **Language:** Go 1.23 (halki native Windows app, stdlib only, zero third-party deps; Electron/web/.sln nahi hai).
- **Toolchain:** Go 1.23+ (https://go.dev/dl), Windows PowerShell. CI: GitHub Actions `windows-latest`.
- **Build command (ek command, koi manual step nahi):**

```powershell
scripts\build.ps1
```

  Debug ke liye: `scripts\build.ps1 -Config Debug` — output `dist\SK-Thunder.exe` aur `dist\SK-Thunder-Demo.exe` me aata hai. Script khud `go vet` + `go test` + build chalata hai, koi step fail ho to wahin ruk jata hai.
- **Run command:**

```powershell
.\dist\SK-Thunder.exe
```

- **CI:** har push par `.github/workflows/build.yml` windows-latest par wahi build command chala kar `dist/` ko artifact `SK-Thunder-dist` ke tor par upload karta hai.

## Install

1. `SK-Thunder-v1.1-Setup.zip` kholo (password nahi hai).
2. `SK-Thunder-v1.1-Setup.exe` chalao, UAC par **Yes**, SmartScreen aaye to **More info → Run anyway** (unsigned installer hai, signing certificate paid hota hai).
3. Desktop se **SK Thunder** kholo.

## Pehla test (2 minute) — P2 parsing v1.3

1. App kholo — pehle **PE file kholo** empty panel aayega.
2. Aam halat me **PE file kholo** dabao to P1 dummy data aayega (`-parse` flag default off hai).
3. Asal parsing ke liye app is tarah chalao: `SK-Thunder.exe -parse` — phir **PE file kholo** se apni exe/dll chuno, worker thread parse karega, progress neeche dikhega, dobara Inspect dabane se cancel. Section row click se Disasm offset + byte preview, string row se Copy / Send to AOB, filter box se strings chhoti hoti hain. Kharab file par error panel aayega, app band nahi hogi.
3. Sections row par click karo — Disasm us offset par khulega.
4. Strings row select karke **Copy** ya **Send to AOB** dabao.
5. Har pane ke header me **?** dabao — asli Urdu guide khulegi.

## Modules

- **Storm Core:** event journal (`journal.jsonl`), checkpoint, 50-step undo, recycle bin.
- **Inspector (P1 gehra):** PE headers, sections table entropy bars ke saath, imports DLL group me, strings filter, TLS callbacks list, compiler + packer signature, signature state, overlay, suspicious imports ishara, risk score breakdown ke saath. Bara file worker thread par progress + Cancel, UI freeze nahi. **? Guide** drawer Roman Urdu me.
- **Layout:** grouped sidebar Analysis / Build / Verify / Keep, Settings alag pane (feature flags), ek accent, ek primary button (▶ Inspect PE), status bar autosave/checkpoint-undo/scope.
- **Update Check:** manifest + SHA256 checksum verify, install khud nahi hota, pehle confirm. `custom` aur `packs` mehfooz.
- **Disasm/AOB:** entry-point hex + bunyaadi mnemonic view, wildcard AOB search. Sach: ye Capstone jaisa full disassembler nahi hai.
- **Build Runner:** koi bhi command (go build / msbuild / cmake), live output, error `file:line` parse, Cancel, build history.
- **Test Deck:** apni exe run, exit code, timing, PASS/FAIL, before/after hash diff.
- **Vault:** workspace save/resume, autosave har 10 second, Export/Import `.stx` (zip + manifest + schema version).
- **Field Guide:** Roman Urdu madad + glossary.
- **Role Split:** AUTO / YOU / AI, AI brief clipboard par copy.
- **Handoff Pack:** `HANDOFF.md`, `context.json`, `adr/`, `manifest.json`, checksums.
- **Pack Loader:** `Documents\SK Thunder\packs\<naam>\pack.json` scan, dummy example pack button+panel. Kharab pack chhup jata hai, app crash nahi hota.
- **Advisor:** Go/MSBuild/CMake/Python/Git/FFmpeg version check, upgrade mashwara. Kuch install nahi karta.
- **Self-Diag:** health, journal, diagnostics export. Crash par `logs\crash.txt` banta hai (asli minidump nahi hai).
- **Ctrl+K:** command palette — inspect/build/test/report/packs/advisor/guide/handoff/undo likh kar Ctrl+K.

## Pack likhna

`packs/mypack/pack.json`:

```json
{"apiVersion":1,"name":"My Pack","version":"1.0.0","entry":"declarative","commands":["mypack.hello"],"panels":["My Panel"],"description":"Mera pack"}
```

Host API v1 declarative hai: pack sirf commands/panels declare karta hai. Native DLL pack is version me nahi hai, taake koi inject/hook wala rasta na khule.

## Data kahan hai

`Documents\SK Thunder\` — workspace.json, journal.jsonl, checkpoints, recycle, reports, handoff, packs, logs. Sab local, internet lazmi nahi, koi key hardcode nahi.

## Source build

Go 1.23+ chahiye (halki native app hai, Electron/C++ VS solution ki jagah — light laptop par load/size kam rakhne ke liye; wajah code comments me hai).

```powershell
scripts\build.ps1 -Config Release
```


Assets: `assets/` me asal CW ProbFixer logo PNG aur `logo.ico` hai. Demo: `demo/main.go` sirf source hai, exe repo me nahi hoti — `scripts\build.ps1` use `dist/` me banata hai, is liye `.gitignore` ke `*.exe` se clash nahi, CI ko source se hi demo milta hai.

Folder layout: `cmd/skthunder` (Windows UI), `internal/thunder` (core), `packs/dummy`, `demo` (apni demo exe ka source), `scripts`, `docs`, `custom` (tumhara code, updater nahi chhoota).

## Troubleshooting

- **Window nahi khuli:** purani copy band karke dobara kholo; crash report `Documents\SK Thunder\logs\crash.txt` dekho.
- **Build command fail:** tool install hai? Advisor dabao, wo bata dega kya mila kya nahi.
- **Inspect fail:** file asal Windows exe/dll hai? Path sahi likha hai?
- **Import .stx fail:** file SK Thunder ki export ki hui hai aur schema version naya to nahi?
- **Antivirus roke:** unsigned exe par kabhi kabhi hota hai; file apni hai to allow karo, warna pehle hash report se mila lo.

## License note

App ka apna code Sajid ka hai. Koi copyrighted binary bundle nahi. Logo asal CW ProbFixer logo hai, badla nahi gaya.
