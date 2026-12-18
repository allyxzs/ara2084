
package main

import (
	"os"
	"strings"
	"testing"
)

func TestCooling(t *testing.T) {
	if CoolingK(2) != 1.5 {
		t.Fatalf("CoolingK(2)=%v", CoolingK(2))
	}
}
func TestTreatySaferThanUnilateral(t *testing.T) {
	a, _ := ScoreScenario(Scenario{"a", "sai", 1, 20, "medium", "treaty", 8})
	b, _ := ScoreScenario(Scenario{"b", "sai", 1, 20, "medium", "unilateral", 8})
	if !(a.Score < b.Score) {
		t.Fatalf("treaty %v !< unilateral %v", a.Score, b.Score)
	}
}
func TestMonitoringHelps(t *testing.T) {
	a, _ := ScoreScenario(Scenario{"a", "mcb", 0.5, 10, "low", "treaty", 10})
	b, _ := ScoreScenario(Scenario{"b", "mcb", 0.5, 10, "low", "treaty", 0})
	if !(a.Score < b.Score) {
		t.Fatal("monitoring should lower risk")
	}
}
func TestTerminationFlag(t *testing.T) {
	it, _ := ScoreScenario(Scenario{"a", "sai", 2, 40, "high", "none", 2})
	found := false
	for _, f := range it.Flags {
		if f == "termination_shock" {
			found = true
		}
	}
	if !found || it.Grade != "severe" {
		t.Fatalf("flags=%v grade=%s", it.Flags, it.Grade)
	}
}
func TestUnknownMethod(t *testing.T) {
	if _, err := ScoreScenario(Scenario{"a", "magic", 1, 1, "low", "treaty", 5}); err == nil {
		t.Fatal("expected error")
	}
}
func TestDemoSummary(t *testing.T) {
	s, err := Assess(DemoScenarios())
	if err != nil || s.Count != 5 || s.Severe != 1 || s.MaxCoolingK != 1.5 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.MeanScore < 49 || s.MeanScore > 50 {
		t.Fatalf("mean=%v", s.MeanScore)
	}
}
func TestGrades(t *testing.T) {
	if GradeOf(90) != "severe" || GradeOf(10) != "low" {
		t.Fatal("grades")
	}
}
func TestChartDeterministic(t *testing.T) {
	if ChartSVG() != ChartSVG() || !strings.Contains(ChartSVG(), "#facc15") {
		t.Fatal("chart")
	}
}
func TestPageTrilingual(t *testing.T) {
	for _, k := range []string{`"en"`, `"pt"`, `"es"`, "localStorage", "data-lang", "termination_shock"} {
		if !strings.Contains(pageHTML, k) {
			t.Fatalf("page missing %s", k)
		}
	}
}
func TestReadmes(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		b, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("missing %s", f)
		}
		if !strings.Contains(string(b), "README.pt-BR.md") || !strings.Contains(string(b), "README.es.md") {
			t.Fatalf("%s does not link translations", f)
		}
	}
}
