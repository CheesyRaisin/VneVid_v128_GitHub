package main

import (
	"encoding/json"
	"os"
	"reflect"
	"testing"
)

func TestV102BankFixture(t *testing.T) {
	b, e := os.ReadFile("/mnt/data/DEMO_Матрица_испытаний_Декоративные_v97.cabank")
	if e != nil {
		t.Skip("demo not present")
	}
	raw, e := unpackProject(b)
	if e != nil {
		t.Fatal(e)
	}
	if e = os.WriteFile("/tmp/v102bank.json", raw, 0600); e != nil {
		t.Fatal(e)
	}
	var p map[string]any
	if e = json.Unmarshal(raw, &p); e != nil {
		t.Fatal(e)
	}
	settings := p["settings"].(map[string]any)
	settings["v102ExportFormat"] = map[string]any{"[\"s\",\"p\"]": map[string]any{"font": 12, "positions": map[string]any{"d:x": []float64{0.25, 0.5}}}}
	edited, _ := json.Marshal(p)
	packed, e := packProject(edited)
	if e != nil {
		t.Fatal(e)
	}
	back, e := unpackProject(packed)
	if e != nil {
		t.Fatal(e)
	}
	var a, c any
	json.Unmarshal(edited, &a)
	json.Unmarshal(back, &c)
	if !reflect.DeepEqual(a, c) {
		t.Fatal("bank roundtrip differs")
	}
}
