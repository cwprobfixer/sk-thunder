# SK Thunder Changelog

## v1.3 — P2 parsing + risk model (branch up/p2-parsing)
- Naya behavior flag ke peeche: `-parse` default off, off ho to P1 dummy data.
- Flag on par asal file open dialog, sirf file parsing, process attach nahi.
- Parser pure Go, stdlib `debug/pe`, koi cgo/naya dep nahi. Truncated/bogus PE par panic nahi, error panel, app zinda.
- PE headers, sections raw+virtual+entropy+flags alag columns, imports DLL grouped, strings filter, TLS callbacks, compiler signature.
- Risk model `docs/adr/0002-risk-model.md`: har signal weight, cap 100, breakdown jod total ke barabar, cap par bhi test assert.
- Bara file worker goroutine, asal progress, cancel, goroutine leak test.
- Section click Disasm offset + byte preview (asal Disasm P3), string copy + send-to-AOB.
- Testdata fixture `internal/thunder/testdata/minimal-pe.bin` 1 KB.
- P1 layout/colors/panes wahi, redesign nahi.

## v1.2 — P1 UI shell (dummy data)
- Dono binding images wala layout/panes/colors/spacing/columns/labels, redesign nahi.
- Sidebar grouped Analysis/Build/Verify/Keep, Settings neeche alag.
- Ek accent, ek primary button per pane, baqi secondary.
- Har pane header me ? drawer, asli Urdu text.
- Status bar: autosave, checkpoint, undo depth, scope line.
- Risk rang score se (0-30 green, 31-60 amber, 61+ red), breakdown jod total ke barabar.
- Sections table raw/virtual alag columns, har row entropy bar.
- Section row click Disasm offset par, string row copy + send-to-AOB.
- Empty state PE file kholo panel, dummy data uske baad. Koi parsing nahi.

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
