package main

import (
	"encoding/json"
	"os"
	"strings"
	"testing"
)

func TestDemoRanking(t *testing.T) {
	d := DemoResult()
	if len(d.Items) != 4 {
		t.Fatalf("items = %d", len(d.Items))
	}
	if d.Items[0].Label != "Venezuela Chuao" {
		t.Fatalf("top = %s", d.Items[0].Label)
	}
	if d.Verdict != "floral" {
		t.Fatalf("verdict = %s", d.Verdict)
	}
	for i := 1; i < len(d.Items); i++ {
		if d.Items[i].Score > d.Items[i-1].Score {
			t.Fatal("ranking not descending")
		}
	}
}

func TestOverallPenalizesAstringency(t *testing.T) {
	base := Entry{Origin: "X", Cacao: 70, Aroma: 8, Acidity: 5, Bitterness: 5, Astringency: 0, Finish: 8}
	harsh := base
	harsh.Astringency = 10
	if Overall(harsh) >= Overall(base) {
		t.Fatal("astringency should lower the score")
	}
}

func TestDominantTraitAndBrightVerdict(t *testing.T) {
	r, err := Analyze(Input{Entries: []Entry{
		{Origin: "Bright", Cacao: 65, Aroma: 6, Acidity: 10, Bitterness: 3, Astringency: 1, Finish: 6},
	}})
	if err != nil {
		t.Fatal(err)
	}
	if r.Verdict != "bright" || r.Items[0].Trait != "acidity" {
		t.Fatalf("verdict=%s trait=%s", r.Verdict, r.Items[0].Trait)
	}
}

func TestEmptyEntriesRejected(t *testing.T) {
	if _, err := Analyze(Input{}); err == nil {
		t.Fatal("expected error")
	}
}

func TestGraficoDeterministic(t *testing.T) {
	if GraficoSVG() != GraficoSVG() {
		t.Fatal("grafico not deterministic")
	}
	if !strings.Contains(GraficoSVG(), "Venezuela Chuao") {
		t.Fatal("grafico missing top origin")
	}
}

func TestI18nAndReadmes(t *testing.T) {
	for _, frag := range []string{`data-lang="en"`, `data-lang="pt"`, `data-lang="es"`, "ara1928-lang"} {
		if !strings.Contains(pageHTML, frag) {
			t.Fatal("page missing " + frag)
		}
	}
	seg := strings.Split(pageHTML, "const I18N=")[1]
	seg = strings.Split(seg, ";\nlet lang")[0]
	var dicts map[string]map[string]string
	if err := json.Unmarshal([]byte(seg), &dicts); err != nil {
		t.Fatal(err)
	}
	if len(dicts["en"]) < 15 || len(dicts["pt"]) != len(dicts["en"]) || len(dicts["es"]) != len(dicts["en"]) {
		t.Fatal("i18n key counts differ")
	}
	for k := range dicts["en"] {
		if _, ok := dicts["pt"][k]; !ok {
			t.Fatal("pt missing " + k)
		}
		if _, ok := dicts["es"][k]; !ok {
			t.Fatal("es missing " + k)
		}
	}
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		data, err := os.ReadFile(f)
		if err != nil {
			t.Fatal(err)
		}
		for _, link := range []string{"README.md", "README.pt-BR.md", "README.es.md", "assets/demo.gif", "assets/print.png", "assets/grafico.svg"} {
			if !strings.Contains(string(data), link) {
				t.Fatalf("%s missing %s", f, link)
			}
		}
	}
}
