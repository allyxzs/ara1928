package main

import "fmt"

func formatScore(s float64) string { return fmt.Sprintf("%.1f", s) }
func itoa(n int) string            { return fmt.Sprintf("%d", n) }
func formatSub(e Entry) string {
	return fmt.Sprintf("%g%% cacao · aroma %g · acidity %g · bitterness %g · astringency %g · finish %g",
		e.Cacao, e.Aroma, e.Acidity, e.Bitterness, e.Astringency, e.Finish)
}
