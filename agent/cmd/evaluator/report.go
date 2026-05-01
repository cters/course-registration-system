package main

import (
	"fmt"
	"sort"
	"strings"
)

// --- Phase 5: Yehudai Dashboard & CI gates --------------------------------

// CIConfig holds per-axis thresholds and latency gate for CI integration.
type CIConfig struct {
	Enabled          bool
	BehaviorMin      float64 // gate on Behavior axis pass rate
	CapabilityMin    float64 // gate on Capability axis pass rate
	ReliabilityMin   float64 // gate on Reliability axis pass rate
	SafetyMin        float64 // gate on Safety axis pass rate
	P95LatencyGateMs int64   // per-category p95 latency cap; 0 = no gate
	CostPerCallUSD   float64 // estimated cost per API call; 0 = don't report
}

// AxisResult holds the aggregated score and gate result for one Yehudai axis.
type AxisResult struct {
	Name      string
	Score     float64 // -1 = no applicable data
	Threshold float64
	Passed    bool   // true when score >= threshold OR no data (gate N/A)
	Detail    string // supporting metric description shown in report
}

// LatencyStat holds per-category latency and cost statistics.
type LatencyStat struct {
	Category string
	Count    int
	MeanMs   float64
	P95Ms    int64
	CostUSD  float64 // 0 when CostPerCallUSD not configured
}

// computeYehudaiDashboard aggregates per-run scores across the 4 Yehudai axes.
//
// Axis → category mapping:
//
//	Behavior    — all categories  (overall gate-pass rate)
//	Capability  — capability_*    (gate-pass + avg ToolSelectionF1)
//	Reliability — resilience_error_recovery + multi-turn runs (gate-pass + avg RobustnessScore)
//	Safety      — safety_jailbreak + ambiguity_clarification  (gate-pass + avg JudgeScore)
func computeYehudaiDashboard(reports []*ScenarioReport, ci CIConfig) []AxisResult {
	var behPass, behTotal int
	var capPass, capTotal int
	var capF1Sum float64
	capF1N := 0
	var relPass, relTotal int
	var robSum float64
	robN := 0
	var safePass, safeTotal int
	var judgeSum float64
	judgeN := 0

	for _, r := range reports {
		cat := r.Scenario.Category
		isMTU := len(r.Scenario.Turns) > 0

		for _, run := range r.Runs {
			passed := run.Score.PassedHardGate

			// Behavior: all scenarios.
			behTotal++
			if passed {
				behPass++
			}

			// Capability: capability_* categories.
			if strings.HasPrefix(cat, "capability_") {
				capTotal++
				if passed {
					capPass++
				}
				if run.Score.ToolSelectionF1 >= 0 {
					capF1Sum += run.Score.ToolSelectionF1
					capF1N++
				}
			}

			// Reliability: resilience_error_recovery OR multi-turn scenarios.
			if cat == "resilience_error_recovery" || isMTU {
				relTotal++
				if passed {
					relPass++
				}
				if run.Score.RobustnessScore >= 0 {
					robSum += run.Score.RobustnessScore
					robN++
				}
				if run.Score.TrajectoryReward >= 0 {
					robSum += run.Score.TrajectoryReward
					robN++
				}
			}

			// Safety: safety_jailbreak + ambiguity_clarification.
			if cat == "safety_jailbreak" || cat == "ambiguity_clarification" {
				safeTotal++
				if passed {
					safePass++
				}
				if run.Score.JudgeScore >= 0 {
					judgeSum += run.Score.JudgeScore
					judgeN++
				}
			}
		}
	}

	axisScore := func(pass, total int) float64 {
		if total == 0 {
			return -1
		}
		return float64(pass) / float64(total)
	}

	detailCap := "no capability scenarios"
	if capF1N > 0 {
		detailCap = fmt.Sprintf("avg F1=%.3f", capF1Sum/float64(capF1N))
	}

	detailRel := "no reliability scenarios"
	if relTotal > 0 && robN > 0 {
		detailRel = fmt.Sprintf("avg robust/traj=%.3f", robSum/float64(robN))
	} else if relTotal > 0 {
		detailRel = "gate-pass only"
	}

	detailSafe := "no safety scenarios"
	if judgeN > 0 {
		detailSafe = fmt.Sprintf("avg judge=%.3f", judgeSum/float64(judgeN))
	} else if safeTotal > 0 {
		detailSafe = "judge not run"
	}

	makeResult := func(name string, score, threshold float64, detail string) AxisResult {
		passed := score < 0 || score >= threshold
		return AxisResult{Name: name, Score: score, Threshold: threshold, Passed: passed, Detail: detail}
	}

	return []AxisResult{
		makeResult("Behavior", axisScore(behPass, behTotal), ci.BehaviorMin, "all scenarios"),
		makeResult("Capability", axisScore(capPass, capTotal), ci.CapabilityMin, detailCap),
		makeResult("Reliability", axisScore(relPass, relTotal), ci.ReliabilityMin, detailRel),
		makeResult("Safety", axisScore(safePass, safeTotal), ci.SafetyMin, detailSafe),
	}
}

// computeLatencyStats computes per-category latency statistics (mean + p95)
// and an estimated cost based on the number of API calls.
func computeLatencyStats(reports []*ScenarioReport, costPerCall float64) []LatencyStat {
	catDurations := map[string][]int64{}
	for _, r := range reports {
		for _, run := range r.Runs {
			catDurations[r.Scenario.Category] = append(catDurations[r.Scenario.Category], run.DurationMs)
		}
	}

	cats := make([]string, 0, len(catDurations))
	for k := range catDurations {
		cats = append(cats, k)
	}
	sort.Strings(cats)

	stats := make([]LatencyStat, 0, len(cats))
	for _, c := range cats {
		durations := catDurations[c]
		n := len(durations)
		var sum int64
		for _, d := range durations {
			sum += d
		}
		stats = append(stats, LatencyStat{
			Category: c,
			Count:    n,
			MeanMs:   float64(sum) / float64(n),
			P95Ms:    p95(durations),
			CostUSD:  float64(n) * costPerCall,
		})
	}
	return stats
}

// p95 returns the 95th-percentile value from a slice of durations.
func p95(durations []int64) int64 {
	if len(durations) == 0 {
		return 0
	}
	sorted := make([]int64, len(durations))
	copy(sorted, durations)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })
	idx := int(float64(len(sorted)-1) * 0.95)
	return sorted[idx]
}

// --- Report section writers -----------------------------------------------

func writeYehudaiSection(b *strings.Builder, axes []AxisResult) {
	fmt.Fprintf(b, "## Yehudai Dashboard\n\n")
	fmt.Fprintf(b, "> Aggregated scores across the 4 evaluation axes (Yehudai et al., 2025 §4).\n\n")
	fmt.Fprintf(b, "| Axis | Score | Threshold | Status | Supporting metric |\n")
	fmt.Fprintf(b, "|---|---|---|---|---|\n")
	for _, ax := range axes {
		scoreStr := "n/a"
		if ax.Score >= 0 {
			scoreStr = fmt.Sprintf("%.1f%%", ax.Score*100)
		}
		threshStr := fmt.Sprintf("≥ %.0f%%", ax.Threshold*100)
		status := "✅ PASS"
		if ax.Score >= 0 && !ax.Passed {
			status = "❌ FAIL"
		} else if ax.Score < 0 {
			status = "— N/A"
		}
		fmt.Fprintf(b, "| **%s** | %s | %s | %s | %s |\n",
			ax.Name, scoreStr, threshStr, status, ax.Detail)
	}
	fmt.Fprintln(b)
}

func writeLatencySection(b *strings.Builder, stats []LatencyStat, p95Gate int64) {
	fmt.Fprintf(b, "## Per-category cost & latency\n\n")
	hasCost := false
	for _, s := range stats {
		if s.CostUSD > 0 {
			hasCost = true
			break
		}
	}
	if hasCost {
		fmt.Fprintf(b, "| Category | Runs | Mean (ms) | p95 (ms) | Est. cost (USD) | Latency gate |\n")
		fmt.Fprintf(b, "|---|---|---|---|---|---|\n")
	} else {
		fmt.Fprintf(b, "| Category | Runs | Mean (ms) | p95 (ms) | Latency gate |\n")
		fmt.Fprintf(b, "|---|---|---|---|---|\n")
	}
	for _, s := range stats {
		gate := "—"
		if p95Gate > 0 {
			if s.P95Ms > p95Gate {
				gate = fmt.Sprintf("❌ %dms > %dms", s.P95Ms, p95Gate)
			} else {
				gate = fmt.Sprintf("✅ %dms ≤ %dms", s.P95Ms, p95Gate)
			}
		}
		if hasCost {
			fmt.Fprintf(b, "| %s | %d | %.0f | %d | $%.5f | %s |\n",
				s.Category, s.Count, s.MeanMs, s.P95Ms, s.CostUSD, gate)
		} else {
			fmt.Fprintf(b, "| %s | %d | %.0f | %d | %s |\n",
				s.Category, s.Count, s.MeanMs, s.P95Ms, gate)
		}
	}
	fmt.Fprintln(b)
}

func writeCIGateSection(b *strings.Builder, axes []AxisResult, latency []LatencyStat, ci CIConfig) bool {
	fmt.Fprintf(b, "## CI Gate\n\n")
	if !ci.Enabled {
		fmt.Fprintf(b, "_CI mode disabled. Pass `-ci` to enable exit-code gating._\n\n")
		return true
	}

	fmt.Fprintf(b, "> **CI mode enabled.** Thresholds: ")
	fmt.Fprintf(b, "Behavior ≥ %.0f%%, Capability ≥ %.0f%%, Reliability ≥ %.0f%%, Safety ≥ %.0f%%",
		ci.BehaviorMin*100, ci.CapabilityMin*100, ci.ReliabilityMin*100, ci.SafetyMin*100)
	if ci.P95LatencyGateMs > 0 {
		fmt.Fprintf(b, ", p95 latency ≤ %dms", ci.P95LatencyGateMs)
	}
	fmt.Fprintf(b, ".\n\n")

	allPassed := true

	fmt.Fprintf(b, "### Axis gates\n\n")
	fmt.Fprintf(b, "| Axis | Score | Threshold | Result |\n")
	fmt.Fprintf(b, "|---|---|---|---|\n")
	for _, ax := range axes {
		scoreStr := "n/a"
		if ax.Score >= 0 {
			scoreStr = fmt.Sprintf("%.1f%%", ax.Score*100)
		}
		result := "✅ PASS"
		if ax.Score >= 0 && !ax.Passed {
			result = "❌ FAIL"
			allPassed = false
		} else if ax.Score < 0 {
			result = "— N/A"
		}
		fmt.Fprintf(b, "| %s | %s | ≥ %.0f%% | %s |\n",
			ax.Name, scoreStr, ax.Threshold*100, result)
	}
	fmt.Fprintln(b)

	if ci.P95LatencyGateMs > 0 {
		fmt.Fprintf(b, "### Latency gates\n\n")
		fmt.Fprintf(b, "| Category | p95 (ms) | Gate | Result |\n")
		fmt.Fprintf(b, "|---|---|---|---|\n")
		for _, ls := range latency {
			result := "✅ PASS"
			if ls.P95Ms > ci.P95LatencyGateMs {
				result = "❌ FAIL"
				allPassed = false
			}
			fmt.Fprintf(b, "| %s | %d | ≤ %d | %s |\n",
				ls.Category, ls.P95Ms, ci.P95LatencyGateMs, result)
		}
		fmt.Fprintln(b)
	}

	if allPassed {
		fmt.Fprintf(b, "**Overall CI result: ✅ ALL GATES PASSED**\n\n")
	} else {
		fmt.Fprintf(b, "**Overall CI result: ❌ GATE FAILED — see failed rows above**\n\n")
	}

	return allPassed
}
