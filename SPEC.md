# SK Thunder by Sajid Khan — SPEC.md

## Lore
Thunder us toofan ka naam hai jo taale pe girta hai, darwaze pe nahi.
Pehle dekhta hai, phir nishana lagata hai, phir nishan chhodta hai.
Teen qasmein:
1. Bina snapshot waar nahi (checkpoint pehle, tabdeeli baad me).
2. Bina wajah kuch nahi badalta (har change ki wajah journal me).
3. Malik ka likha mita ke apna nahi likhta (`src/custom/` aur `packs/`
   updater kabhi nahi chhoota).

## Scope line (sab se ahem)
App Sajid ke apne projects/binaries ke liye hai: parho, build karo,
chala kar test karo, report nikalo. Koi hooking library nahi, koi
MinHook/proxy DLL/TLS injector nahi, kisi doosre software ko patch ya
inject nahi — ye future plan bhi nahi hai. Packs declarative data hain
(pack.json), native inject code nahi.

## Stack
- Asal spec: VS 2022 multi-project (Thunder.exe, StormCore.lib, PackSDK,
  tests), Win32 + Dear ImGui D3D11, spdlog, SQLite WAL, vcpkg (LIEF,
  Capstone, Zydis, nlohmann-json, fmt, ImGui), C++20 /W4 /permissive-.
- Shipped v1.0 (wajah): halki native Windows app (Go stdlib, zero deps,
  local JSON data `Documents\SK Thunder`) taake light laptop par Setup
  ~3.7 MB rahe, zero-cost aur bina internet chale. C++20/ImGui/SQLite
  migration tab hogi jab Sajid kahe; module boundaries isi spec par hain
  taake migration me behavior na badle.

## Modules
1. **Storm Core** — event bus, journal (JSONL), 50-step undo, recycle bin
   (delete nahi), checkpoint (copy + SHA256).
2. **Inspector** — PE headers, sections, entropy, imports (DLL+functions),
   strings ASCII/UTF-16, TLS/CLR/debug directory, compiler signature
   (Go/MSVC/GCC/.NET/Rust/Delphi), risk score wajah ke saath. Sirf file
   parsing, read-only.
3. **Disasm** — entry-point hex + bunyaadi mnemonic view, byte nav, AOB
   wildcard search (`48 8B ?? ??`), xref list. Read-only. (Full Capstone
   view C++ migration ke saath; abhi bunyaadi view saaf likha hai.)
4. **Build Runner** — MSBuild/vcpkg/go/cmake child process, live output,
   error `file:line` parse + jump-to-line, artifacts copy, build history,
   Cancel.
5. **Self-Diag** — apna process health, structured log, crash report
   export (abhi text `logs\crash.txt`; asli minidump C++ phase me).
6. **Test Deck** — apni build chalao, exit code, timing, pass/fail table,
   before/after hash diff, regression list.
7. **Vault** — save/resume, autosave 10s, crash journal, `.stx`
   import/export (zip + manifest + schema version + migration; import se
   pehle purana checkpoint), FTS5 knowledge base (SQLite phase me; abhi
   local JSON index).
8. **Field Guide** — first-run tour, har pane header me "?" drawer (ye kya
   hai, kya kar sakte hain, kya advisable hai), simple Urdu glossary,
   current state ke hisaab se next step.
9. **Role Split** — har step tag AUTO / YOU / AI, "sirf mera kaam" filter,
   AI steps ka copy-ready brief.
10. **Handoff Pack** — milestone pe `handoff/` auto-update: HANDOFF.md,
    context.json, adr/, manifest.json, checksums. "Copy brief" button.
11. **Pack Loader** — `packs/` scan, pack.json (apiVersion, name, entry,
    commands, panels), declarative host contract (log, storage,
    registerCommand, registerPanel, getCurrentFile — docs/pack-contract.md),
    hot reload, missing/failing pack = feature chhup jaye, app crash na
    ho. Settings me Extensions tab. Dummy example pack lazmi.
12. **Advisor** — dep/tool version check (Go/MSBuild/CMake/Python/Git/
    FFmpeg), upgrade suggest. Kuch khud install nahi karta.
13. **Report** — findings, manifest, checksums, markdown + JSON export,
    project zip.

## Layout rules (hard-lock)
- Sidebar grouped: **Analysis / Build / Verify / Keep**. Flat list nahi.
- Settings alag pane. Inspector me sirf data (sections table, entropy
  bars, imports, risk breakdown).
- Ek accent rang. Ek hi primary button per pane (build), baqi secondary.
- Guide har pane header me "?".
- Status bar: autosave, checkpoint, undo depth, scope line.
- Dark theme, mono disasm, Ctrl+K command palette, worker threads,
  progress + cancel, empty states with demo data, Roman Urdu/English labels.

## Phases
- P0 toolchain check script (cl, SDK, vcpkg, CMake, git, admin) + report
- P1 shell + core + DB + flags
- P2 inspector
- P3 disasm + AOB
- P4 build runner
- P5 self-diag + minidump
- P6 test deck + diff
- P7 vault + export/import
- P8 field guide + role split + handoff
- P9 pack loader + SDK + dummy pack
- P10 advisor + report + installer

Status: v1.0 me P1–P10 ke bunyaadi working hisse shipped hain (halki
native build); P0 is repo bootstrap ke saath add hua. Baqi gehraai
(Capstone disasm, minidump, SQLite FTS5, C++ migration) Sajid ke kehne par.

## Done criteria
- Solution/app khulta hai, x64 clean build, bina net chalta hai.
- Apni demo exe pe inspect → build → test → report poora loop.
- Dummy pack UI me button + panel add kare aur unload ho jaye.
- `.stx` dusri machine pe import ho. Handoff pack bane.
- README me setup, pack likhna, glossary, license table.
- Har phase ke baad 5-line report: kya bana · build result · files ·
  kya adhoora · next phase.

## Mat karo
Ek file me sab na thoso. Fake progress na lagao. TODO chhod ke done na
kaho. Hooking library lazmi na karo — aur add bhi na karo.
