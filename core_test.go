package main

import (
	"math"
	"os"
	"strings"
	"testing"
)

func TestDemoFirstValue(t *testing.T) {
	r, err := compute(demoInput())
	if err != nil { t.Fatal(err) }
	if math.Abs(r.ShakingIndex-(112.75)) > 0.01 { t.Fatalf("shaking_index=%v want 112.75", r.ShakingIndex) }
}
func TestInvalid(t *testing.T) {
	if _, err := compute(Input{1010, 35, 120, 62}); err == nil { t.Fatal("expected error") }
}
func TestGraficoDeterministicAndFile(t *testing.T) {
	if graficoSVG() != graficoSVG() { t.Fatal("not deterministic") }
	b, err := os.ReadFile("assets/grafico.svg")
	if err != nil { t.Fatal(err) }
	if string(b) != graficoSVG() { t.Fatal("grafico.svg differs from generated") }
}
func TestTrilingualPage(t *testing.T) {
	for _, tok := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "localStorage", `"title"`, "f_magnitude", "r_shaking_index"} {
		if !strings.Contains(paginaHTML, tok) { t.Fatalf("page missing %s", tok) }
	}
	if c := strings.Count(paginaHTML, `"f_magnitude":`); c != 3 { t.Fatalf("f_ count=%d want 3", c) }
	if c := strings.Count(paginaHTML, `"r_shaking_index":`); c != 3 { t.Fatalf("r_ count=%d want 3", c) }
}
func TestReadmesAndAssets(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil { t.Fatal(err) }
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(b), link) { t.Fatalf("%s missing %s", f, link) }
		}
	}
	for _, f := range []string{"assets/logo.svg", "assets/print.png", "assets/demo.gif", "assets/grafico.svg"} {
		fi, err := os.Stat(f)
		if err != nil || fi.Size() < 100 { t.Fatalf("asset %s: %v", f, err) }
	}
}
