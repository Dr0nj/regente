package packing

import (
	"strings"
	"testing"
)

func TestLosslessStorage(t *testing.T) {
	for _, raw := range []string{"{}", strings.Repeat("garantias de recuperação ", 3000), strings.Repeat("a", 2<<20)} {
		body := Encode(raw)
		got, err := Decode(body, MaxPlan)
		if err != nil || got != raw {
			t.Fatal("dados alterados", err)
		}
		if len(body) > len(raw) {
			t.Fatal("expansão")
		}
		if raw != body {
			if _, err = Decode(body, len(raw)-1); err == nil {
				t.Fatal("limite ignorado")
			}
			if _, err = Decode(body[:len(body)-1], MaxPlan); err == nil {
				t.Fatal("cauda truncada")
			}
		}
	}
}
