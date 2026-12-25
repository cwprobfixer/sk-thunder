# ADR Build Runner

Ek pane, ek process, ek timeout. Koi plugin nahi.

- `cmd /c` se chalta hai taake .bat/.ps1 bhi chalein.
- CREATE_NO_WINDOW: console window nahi khulti. CREATE_NEW_PROCESS_GROUP: tree kill ke liye.
- Cancel/timeout par `taskkill /T /F` — poora tree marta hai, sirf cmd nahi.
- Output do pipes (stdout/stderr) se line-by-line, 5000 line cap.
- `ParseErrorLine` sirf `file:line:col:` pattern. Log prefix (`[err]`, `> [!]`, time) parse se pehle strip hota hai.
- Error line click par Notepad: buildOut par GWLP_WNDPROC subclass, WM_LBUTTONUP par caret line. EN_SELCHANGE par bharosa nahi, read-only EDIT par wo nahi aata.
- Path absolute banaya jata hai (buildDir join + filepath.Abs).
- Pass par artifact copy + dono taraf sha256; mismatch par skip + warn; `sha256sums.txt` likha jata hai.
- History SQLite `logs/history.db`, `modernc.org/sqlite` (pure Go, cgo nahi, cross-build barqarar).
