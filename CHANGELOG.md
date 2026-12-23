# SK Thunder Changelog

## Repo saaf
- Root `build.sh` hataya, Windows-only `scripts/build.ps1` hi build hai.
- `src/` hataya: asli entry `cmd/skthunder` hai, user code ab `custom/` aur `packs/` me.
- Demo exe repo me nahi, `demo/main.go` source se build hoti hai.

## v1.1 — P1 Inspector gehra
- PE headers gehre: SizeOfImage, headers, checksum, characteristics, entry section.
- Sections table: VA, raw/virt size, entropy bar, exec/write.
- Imports DLL group me, suspicious imports ishara wajah ke saath.
- Strings filter field. TLS callbacks list (sirf parhna).
- Compiler + packer signature, signature state (signed/unsigned), overlay size.
- Risk score breakdown: har category ke points aur wajah.
- Bara file worker thread, asal bytes progress, Cancel, UI freeze nahi.
- Layout hard-lock: grouped sidebar Analysis/Build/Verify/Keep, Settings alag
  pane feature flags ke saath, ek accent, ek primary button, status bar
  autosave/undo depth/scope, Ctrl+K palette.
- Inspector ? Guide drawer Roman Urdu me.
- Safe Update Check: manifest + SHA256, confirm ke baghair install nahi.
- Pack loader declarative hi hai, native DLL load nahi.

## v1.0
- Pehla workbench: inspect, build, test, report, vault, handoff, dummy pack.
