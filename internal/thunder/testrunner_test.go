package thunder

import (
    "strings"
    "testing"
)

func TestParseTestJSON(t *testing.T) {
    in := `{"Action":"run","Package":"p","Test":"TestA"}
{"Action":"output","Package":"p","Test":"TestA","Output":"=== RUN\n"}
{"Action":"pass","Package":"p","Test":"TestA","Elapsed":0.01}
{"Action":"run","Package":"p","Test":"TestB"}
{"Action":"fail","Package":"p","Test":"TestB","Elapsed":0.02}
{"Action":"skip","Package":"p","Test":"TestC"}
{"Action":"pass","Package":"p","Test":""}`
    res, err := ParseTestJSON(strings.NewReader(in))
    if err != nil {
        t.Fatal(err)
    }
    if len(res) != 3 {
        t.Fatalf("3 results chahiye, mile %d", len(res))
    }
    p, f, s := CountTests(res)
    if p != 1 || f != 1 || s != 1 {
        t.Fatalf("count galat: %d/%d/%d", p, f, s)
    }
    if res[0].Test != "TestA" || res[0].Status != "pass" {
        t.Fatalf("pehla result galat: %+v", res[0])
    }
}
