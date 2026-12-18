
// Package main: ARA 2084 Geoengineering Scenarios Lab.
// Simplified educational model of solar geoengineering scenarios.
// Invented coefficients; not a climate model, not policy advice.
package main

import (
	"fmt"
	"math"
	"sort"
)

type Scenario struct {
	Name       string  `json:"name"`
	Method     string  `json:"method"` // sai|mcb|cirrus|shades
	ForcingWm2 float64 `json:"forcing_wm2"`
	Years      float64 `json:"years"`
	GHG        string  `json:"ghg"` // high|medium|low
	Governance string  `json:"governance"` // treaty|unilateral|none
	Monitoring float64 `json:"monitoring"` // 0..10
}
type Input struct {
	Scenarios []Scenario `json:"scenarios"`
}
type Item struct {
	Name    string   `json:"name"`
	Score   float64  `json:"score"` // risk 0..100, higher is worse
	Grade   string   `json:"grade"`
	Detail  string   `json:"detail"`
	Flags   []string `json:"flags"`
	Cooling float64  `json:"cooling_k"`
}
type Summary struct {
	Items       []Item  `json:"items"`
	MeanScore   float64 `json:"mean_score"`
	MaxCoolingK float64 `json:"max_cooling_k"`
	Severe      int     `json:"severe"`
	Count       int     `json:"count"`
	HeroValue   float64 `json:"hero_value"`
	HeroDisplay string  `json:"hero_display"`
	HeroDetail  string  `json:"hero_detail"`
}

func methodBase(m string) (float64, bool) {
	switch m {
	case "sai":
		return 45, true
	case "mcb":
		return 30, true
	case "cirrus":
		return 25, true
	case "shades":
		return 20, true
	}
	return 0, false
}

// CoolingK: toy equilibrium response, 0.75 K per W/m2 of cooling forcing.
func CoolingK(forcing float64) float64 { return forcing * 0.75 }

func GradeOf(score float64) string {
	switch {
	case score >= 75:
		return "severe"
	case score >= 55:
		return "high"
	case score >= 35:
		return "moderate"
	default:
		return "low"
	}
}

func ScoreScenario(s Scenario) (Item, error) {
	base, ok := methodBase(s.Method)
	if !ok {
		return Item{}, fmt.Errorf("unknown method %q", s.Method)
	}
	if s.Name == "" || s.ForcingWm2 < 0 || s.Years < 0 || s.Monitoring < 0 || s.Monitoring > 10 {
		return Item{}, fmt.Errorf("invalid scenario %q", s.Name)
	}
	risk := base + math.Min(s.ForcingWm2*12, 30)
	if s.Years > 30 {
		risk += 10
	}
	switch s.GHG {
	case "high":
		risk += 12
	case "medium":
		risk += 5
	case "low":
	default:
		return Item{}, fmt.Errorf("unknown ghg path %q", s.GHG)
	}
	switch s.Governance {
	case "none":
		risk += 18
	case "unilateral":
		risk += 10
	case "treaty":
		risk -= 8
	default:
		return Item{}, fmt.Errorf("unknown governance %q", s.Governance)
	}
	risk -= 1.2 * s.Monitoring
	risk = math.Max(2, math.Min(98, risk))
	cooling := CoolingK(s.ForcingWm2)
	flags := []string{}
	if s.Years >= 20 && s.ForcingWm2 >= 1 {
		flags = append(flags, "termination_shock", "plan_exit")
	}
	if s.Method == "sai" {
		flags = append(flags, "ozone_risk")
	}
	if (s.Method == "sai" || s.Method == "mcb") && s.ForcingWm2 > 1.5 {
		flags = append(flags, "rainfall_shift")
	}
	if s.Governance != "treaty" {
		flags = append(flags, "governance_gap", "require_treaty")
	}
	if s.GHG == "high" {
		flags = append(flags, "masking_emissions", "pair_with_cuts")
	}
	if s.Monitoring < 5 {
		flags = append(flags, "weak_monitoring", "fund_monitoring")
	}
	if s.Years > 30 {
		flags = append(flags, "long_commitment")
	}
	return Item{Name: s.Name, Score: math.Round(risk*10) / 10, Grade: GradeOf(risk),
		Detail: fmt.Sprintf("%s · cooling %.2f K · %.0f years · GHG %s · %s · monitoring %.0f/10",
			s.Method, cooling, s.Years, s.GHG, s.Governance, s.Monitoring),
		Flags: flags, Cooling: math.Round(cooling*100) / 100}, nil
}

func Assess(scenarios []Scenario) (Summary, error) {
	if len(scenarios) == 0 {
		return Summary{}, fmt.Errorf("no scenarios")
	}
	items := make([]Item, 0, len(scenarios))
	sum, maxCooling := 0.0, 0.0
	severe := 0
	for _, s := range scenarios {
		it, err := ScoreScenario(s)
		if err != nil {
			return Summary{}, err
		}
		items = append(items, it)
		sum += it.Score
		if it.Cooling > maxCooling {
			maxCooling = it.Cooling
		}
		if it.Grade == "severe" {
			severe++
		}
	}
	sort.Slice(items, func(i, j int) bool { return items[i].Score > items[j].Score })
	mean := math.Round(sum/float64(len(items))*10) / 10
	return Summary{Items: items, MeanScore: mean, MaxCoolingK: maxCooling, Severe: severe,
		Count: len(items), HeroValue: math.Min(100, maxCooling*50),
		HeroDisplay: fmt.Sprintf("%.2f K", maxCooling),
		HeroDetail:  "strongest cooling in the set (toy model, 0.75 K per W/m2) — the thicker the veil, the deeper the commitment"}, nil
}

func DemoScenarios() []Scenario {
	return []Scenario{
		{"SAI unilateral, big and fast", "sai", 2.0, 40, "high", "unilateral", 3},
		{"SAI treaty, modest and watched", "sai", 0.8, 25, "medium", "treaty", 9},
		{"Marine cloud brightening, regional", "mcb", 0.6, 15, "medium", "treaty", 7},
		{"Cirrus thinning pilot", "cirrus", 0.4, 10, "low", "treaty", 8},
		{"Space shades, century scale", "shades", 1.5, 80, "high", "none", 5},
	}
}
