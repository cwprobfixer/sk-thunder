# SK Thunder — AGENTS.md

Owner: Sajid Ali Khan Baloch (Sajid Khan), CW ProbFixer, WhatsApp 03000241525.
Purpose: Windows workbench to read/inspect, build, run-test and report on
Sajid's OWN binaries and projects.

## Scope line (hard)
- Everything happens inside this app, on Sajid's own projects only.
- No hooking library. No MinHook, no proxy DLL, no TLS injector, no
  patching or injecting into any other software. This is not a future
  plan either — it will not be added in any pack or phase.
- Packs are declarative (pack.json: commands/panels as data). A pack that
  fails to load hides its feature; the app never crashes because of a pack.

## Rules
1. Sawal mat poocho. Ambiguity pe best-practice default khud lo, wajah
   comment me likho.
2. Har phase ke baad clean build + changelog. TODO chhod ke "done" na kaho.
   Fake progress bars nahi — progress asal kaam se aaye.
3. Deps sirf MIT/BSD/Apache/LGPL-dynamic, pinned version. Koi copyrighted
   binary bundle nahi. (Current build: zero third-party deps — stdlib only,
   taake light laptop par load kam rahe aur offline chale.)
4. Sab local, bina internet bhi chale. Keys kabhi code me hardcode nahi;
   zaroorat pade to Windows Credential Manager / app Settings (masked,
   sirf isi PC par).
5. User code sirf `src/custom/` aur `packs/` me. Updater inhe kabhi na chhue.
6. Target C++20 /W4 /permissive- zero warning x86+x64 tha; current shipped
   build halki native Windows app hai (Go, stdlib) taake Sajid ke light
   laptop (i5 8th gen, 24GB, 256GB) par size/load kam rahe. C++ migration
   sirf tab jab Sajid khud kahe — wajah SPEC.md me likhi hai.
7. Har naya behavior feature flag ke peeche, default **off**. Flag on kiye baghair purana behavior hi chale; flag ka naam aur wajah code comment me likho.
8. Build verify: `scripts/build.ps1 -Config Debug` (Windows) — yahan Linux
   par `go vet` + Windows cross-vet + tests.
9. Har button wired ho: handler se visible effect tak. Window class
   registration test lazmi (createWindow ki har class register ho).
10. Branding: asal CW ProbFixer logo unchanged, Founder Sajid Ali Khan
    Baloch, WhatsApp 03000241525. Version har jagah ek: file name, zip,
    app ke andar, preview, message.
11. Delivery: Setup zip bina password + complete code zip, same message.
    Windows runtime test ka jhoota dawa nahi — Sajid ka laptop test asal hai.
