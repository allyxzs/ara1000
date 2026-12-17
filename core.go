package main

import (
	"fmt"
	"math"
	"sort"
)

type Reading struct {
	Reach          string  `json:"reach"`
	LevelM         float64 `json:"level_m"`
	FlowM3S        float64 `json:"flow_m3s"`
	TurbidityNTU   float64 `json:"turbidity_ntu"`
	RainMM         float64 `json:"rain_mm"`
	PreviousLevelM float64 `json:"previous_level_m"`
}

type ReachReport struct {
	Reach     string  `json:"reach"`
	LevelM    float64 `json:"level_m"`
	Status    string  `json:"status"` // normal|attention|alert|flood
	Severity  int     `json:"severity"`
	TrendM    float64 `json:"trend_m"`
	Turbidity string  `json:"turbidity"` // clear|cloudy|muddy|very_muddy
	FlowM3S   float64 `json:"flow_m3s"`
	RainMM    float64 `json:"rain_mm"`
}

type Summary struct {
	Agent       string        `json:"agent"`
	Date        string        `json:"date"`
	Count       int           `json:"count"`
	MaxLevelM   float64       `json:"max_level_m"`
	WorstReach  string        `json:"worst_reach"`
	MeanFlowM3S float64       `json:"mean_flow_m3s"`
	TotalRainMM float64       `json:"total_rain_mm"`
	Alerts      []ReachReport `json:"alerts"`
	Reports     []ReachReport `json:"reports"`
}

// LevelStatus classifies a gauge level: <3 normal, <4 attention, <5 alert, >=5 flood.
func LevelStatus(level float64) (string, int) {
	switch {
	case level >= 5:
		return "flood", 3
	case level >= 4:
		return "alert", 2
	case level >= 3:
		return "attention", 1
	default:
		return "normal", 0
	}
}

func TurbidityClass(ntu float64) string {
	switch {
	case ntu >= 150:
		return "very_muddy"
	case ntu >= 50:
		return "muddy"
	case ntu >= 20:
		return "cloudy"
	default:
		return "clear"
	}
}

func round2(v float64) float64 { return math.Round(v*100) / 100 }

func Analyze(readings []Reading) (Summary, error) {
	if len(readings) == 0 {
		return Summary{}, fmt.Errorf("no readings")
	}
	s := Summary{Agent: "ara1000", Date: "2026-12-17", Count: len(readings), Alerts: []ReachReport{}}
	var flowSum float64
	for _, r := range readings {
		if r.Reach == "" {
			return Summary{}, fmt.Errorf("reading without reach")
		}
		if r.LevelM < 0 || r.FlowM3S < 0 || r.TurbidityNTU < 0 || r.RainMM < 0 {
			return Summary{}, fmt.Errorf("negative value in %s", r.Reach)
		}
		status, sev := LevelStatus(r.LevelM)
		rep := ReachReport{Reach: r.Reach, LevelM: r.LevelM, Status: status, Severity: sev,
			TrendM: round2(r.LevelM - r.PreviousLevelM), Turbidity: TurbidityClass(r.TurbidityNTU),
			FlowM3S: r.FlowM3S, RainMM: r.RainMM}
		s.Reports = append(s.Reports, rep)
		if sev > 0 {
			s.Alerts = append(s.Alerts, rep)
		}
		if r.LevelM > s.MaxLevelM {
			s.MaxLevelM = r.LevelM
			s.WorstReach = r.Reach
		}
		flowSum += r.FlowM3S
		s.TotalRainMM += r.RainMM
	}
	s.MeanFlowM3S = round2(flowSum / float64(len(readings)))
	s.TotalRainMM = round2(s.TotalRainMM)
	sort.SliceStable(s.Alerts, func(i, j int) bool {
		if s.Alerts[i].Severity != s.Alerts[j].Severity {
			return s.Alerts[i].Severity > s.Alerts[j].Severity
		}
		return s.Alerts[i].LevelM > s.Alerts[j].LevelM
	})
	sort.SliceStable(s.Reports, func(i, j int) bool { return s.Reports[i].LevelM > s.Reports[j].LevelM })
	return s, nil
}

func DemoReadings() []Reading {
	return []Reading{
		{"Upper Verde", 2.18, 41.5, 18, 4.2, 2.05},
		{"Bridge km 42", 4.62, 186.0, 142, 38.5, 4.10},
		{"Porto Baixo", 3.34, 97.2, 64, 21.0, 3.41},
		{"Foz Serena", 5.18, 240.8, 210, 52.3, 4.86},
		{"Cachoeira Alta", 1.42, 22.9, 9, 1.8, 1.40},
	}
}
