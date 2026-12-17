package main

import (
	"os"
	"strings"
	"testing"
)

func TestLevelStatus(t *testing.T) {
	cases := []struct {
		v float64
		s string
	}{{1, "normal"}, {3, "attention"}, {4.2, "alert"}, {5, "flood"}}
	for _, c := range cases {
		if s, _ := LevelStatus(c.v); s != c.s {
			t.Errorf("%v: %s != %s", c.v, s, c.s)
		}
	}
}
func TestTurbidity(t *testing.T) {
	if TurbidityClass(5) != "clear" || TurbidityClass(200) != "very_muddy" {
		t.Fatal("turbidity")
	}
}
func TestAnalyzeDemo(t *testing.T) {
	s, err := Analyze(DemoReadings())
	if err != nil || s.Count != 5 || s.WorstReach != "Foz Serena" || len(s.Alerts) != 3 {
		t.Fatalf("%+v %v", s, err)
	}
	if s.Alerts[0].Status != "flood" {
		t.Fatal("alerts not sorted by severity")
	}
}
func TestAnalyzeErrors(t *testing.T) {
	if _, err := Analyze(nil); err == nil {
		t.Fatal("empty should fail")
	}
	if _, err := Analyze([]Reading{{Reach: "x", LevelM: -1}}); err == nil {
		t.Fatal("negative should fail")
	}
}
func TestChartDeterministic(t *testing.T) {
	a, b := ChartSVG(DemoReadings()), ChartSVG(DemoReadings())
	if a != b || !strings.Contains(a, "Foz Serena") {
		t.Fatal("chart")
	}
}
func TestTrilingualPage(t *testing.T) {
	for _, needle := range []string{"en:{", "pt:{", "es:{", "localStorage", "ara1000-lang", `data-lang="en"`, `data-lang="pt"`, `data-lang="es"`} {
		if !strings.Contains(pageHTML, needle) {
			t.Errorf("page missing %s", needle)
		}
	}
	// same key set in the three dictionaries: each key appears 3 times as "key:"
	for _, key := range []string{"title", "subtitle", "gauge", "indicators", "alertlist", "analyze", "limits"} {
		if n := strings.Count(pageHTML, "{"+key+":\"") + strings.Count(pageHTML, ","+key+":\""); n != 3 {
			t.Errorf("key %s appears %d times, want 3", key, n)
		}
	}
}
func TestReadmesTrilingual(t *testing.T) {
	for _, f := range []string{"README.md", "README.pt-BR.md", "README.es.md"} {
		raw, err := os.ReadFile(f)
		if err != nil {
			t.Fatalf("%s: %v", f, err)
		}
		for _, link := range []string{"README.pt-BR.md", "README.es.md", "assets/demo.gif"} {
			if !strings.Contains(string(raw), link) {
				t.Errorf("%s missing %s", f, link)
			}
		}
	}
}
