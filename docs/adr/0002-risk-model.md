# ADR 0002 — Risk model (P2)

Status: accepted, P2 parsing ke saath. Scope wahi hai: sirf Sajid ki apni
binaries, sirf file parsing, koi process attach/patch/hook nahi. Score
triage ke liye hai, saboot nahi ke file kharab hai.

## Signals aur weights

| Signal | Weight | Wajah |
|---|---:|---|
| Section entropy > 7.2 (har section) | 20 | Packed/compressed ho sakta hai |
| Section executable + writable (RWX, har section) | 25 | Code likha bhi ja sakta hai, chala bhi |
| Packer signature | 20 | Asal code chhupa hua hai |
| Suspicious import (har function) | 5 | Sirf ishara, apni app me wajah dekho |
| Unsigned binary | 10 | SmartScreen/AV sawal kar sakta hai |
| Overlay > 64 KB | 10 | Sections ke baad chhupa data |
| TLS callbacks maujood | 5 | Entry se pehle code chalta hai |
| ASLR (DYNAMIC_BASE) off | 10 | Mitigation kamzor |
| NX (NX_COMPAT) off | 10 | Mitigation kamzor |
| Debug/PDB directory nahi | 5 | Symbols nahi milenge |

## Cap aur breakdown

- Total cap **100** hai.
- Breakdown ka jod hamesha total ke barabar hota hai, cap par bhi.
- Raw jod 100 se zyada ho to har item ke points proportionally scale
  hote hain (`points * 100 / rawTotal`), rounding ka farq sab se bare
  item me adjust hota hai taake sum == 100 exactly rahe.
- Test `TestRiskCapSumEqualsTotal` cap wali halat me bhi
  `sum == total` assert karta hai.

## Rang (P1 layout se)

0–30 green, 31–60 amber, 61+ red. Rang score se banta hai, alag se
hardcode nahi hota.
