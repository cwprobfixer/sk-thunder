package thunder
import "testing"
func TestParseErrors(t *testing.T){if len(ParseErrors("main.go:10:5: error"))!=1{t.Fatal("parse")}}
func TestStates(t *testing.T){if Idle!="Idle"||Timeout!="Timeout"{t.Fatal("state")}}
func TestMarkErrors(t *testing.T){if MarkErrors("a.go:1:2: x")=="a.go:1:2: x"{t.Fatal("mark")}}
