package main

import (
	"errors"
	"math"
	"sort"
)

// Entry is one tasted bar with 0-10 notes.
type Entry struct {
	Origin      string  `json:"origin"`
	Cacao       float64 `json:"cacao"`
	Aroma       float64 `json:"aroma"`
	Acidity     float64 `json:"acidity"`
	Bitterness  float64 `json:"bitterness"`
	Astringency float64 `json:"astringency"`
	Finish      float64 `json:"finish"`
}

type Input struct {
	Entries []Entry `json:"entries"`
}

type Item struct {
	Label string  `json:"label"`
	Value string  `json:"value"`
	Sub   string  `json:"sub"`
	Level int     `json:"level"`
	Score float64 `json:"score"`
	Trait string  `json:"dominantTrait"`
}

type Result struct {
	Verdict string   `json:"verdict"`
	Pairing string   `json:"pairing"`
	KPIs    []string `json:"kpis"`
	Items   []Item   `json:"items"`
}

func clamp10(v float64) float64 { return math.Max(0, math.Min(10, v)) }

// Overall weights aroma/finish most and penalizes astringency.
func Overall(e Entry) float64 {
	raw := 0.30*clamp10(e.Aroma) + 0.15*clamp10(e.Acidity) + 0.15*clamp10(e.Bitterness) +
		0.30*clamp10(e.Finish) - 0.10*clamp10(e.Astringency)
	return math.Round(raw*100) / 10 // 0-100 scale, one decimal
}

func DominantTrait(e Entry) string {
	traits := []struct {
		name string
		v    float64
	}{
		{"aroma", clamp10(e.Aroma)}, {"acidity", clamp10(e.Acidity)},
		{"bitterness", clamp10(e.Bitterness)}, {"finish", clamp10(e.Finish)},
	}
	best := traits[0]
	for _, t := range traits[1:] {
		if t.v > best.v {
			best = t
		}
	}
	return best.name
}

func Analyze(in Input) (Result, error) {
	if len(in.Entries) == 0 {
		return Result{}, errors.New("entries must be a non-empty array")
	}
	type scored struct {
		e     Entry
		score float64
	}
	ranked := make([]scored, 0, len(in.Entries))
	for _, e := range in.Entries {
		if e.Origin == "" {
			e.Origin = "unnamed origin"
		}
		ranked = append(ranked, scored{e, Overall(e)})
	}
	sort.SliceStable(ranked, func(i, j int) bool {
		if ranked[i].score != ranked[j].score {
			return ranked[i].score > ranked[j].score
		}
		return ranked[i].e.Origin < ranked[j].e.Origin
	})
	top := ranked[0]
	verdict, pairing := "balanced", "any direction"
	switch DominantTrait(top.e) {
	case "aroma":
		verdict, pairing = "floral", "delicate tea"
	case "acidity":
		verdict, pairing = "bright", "fresh fruit / citrus"
	case "bitterness", "finish":
		verdict, pairing = "deep", "coffee / roasted nuts"
	}
	items := make([]Item, 0, len(ranked))
	for _, r := range ranked {
		items = append(items, Item{
			Label: r.e.Origin,
			Value: formatScore(r.score),
			Sub: formatSub(r.e),
			Level: int(math.Round(r.score)),
			Score: r.score,
			Trait: DominantTrait(r.e),
		})
	}
	return Result{
		Verdict: verdict, Pairing: pairing,
		KPIs:  []string{top.e.Origin, formatScore(top.score), itoa(len(ranked))},
		Items: items,
	}, nil
}

func DemoInput() Input {
	return Input{Entries: []Entry{
		{Origin: "Ecuador Nacional", Cacao: 70, Aroma: 9, Acidity: 6, Bitterness: 5, Astringency: 3, Finish: 9},
		{Origin: "Madagascar Sambirano", Cacao: 72, Aroma: 8, Acidity: 9, Bitterness: 4, Astringency: 2, Finish: 8},
		{Origin: "Ghana Forastero", Cacao: 75, Aroma: 7, Acidity: 3, Bitterness: 7, Astringency: 5, Finish: 7},
		{Origin: "Venezuela Chuao", Cacao: 68, Aroma: 10, Acidity: 5, Bitterness: 4, Astringency: 2, Finish: 10},
	}}
}

func DemoResult() Result {
	r, _ := Analyze(DemoInput())
	return r
}
