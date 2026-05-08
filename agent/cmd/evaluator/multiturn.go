package main

import (
	"context"
	"log"
	"time"

	"gitlab.com/dacn9315724/course-registration-ddd/agent"
	"gitlab.com/dacn9315724/course-registration-ddd/agent/cmd/evaluator/perturb"
)

// runMultiTurn evaluates a scenario whose Turns slice is non-empty.
//
// Each turn's UserPrompt is applied to the graph produced by the previous turn,
// simulating a multi-step modification session. The gate is evaluated per turn
// and aggregated into TrajectoryReward.
func runMultiTurn(
	ctx context.Context,
	agt *agent.DecisionGraphAgent,
	sc Scenario,
	schemas map[string]string,
	cfg RunConfig,
) RunResult {
	start := time.Now()

	sentinel := RunScore{
		JudgeScore:         -1,
		ParameterAccuracy:  -1,
		GraphIsoEquivalent: -1,
		TrajectoryReward:   -1,
		RobustnessScore:    -1,
		RecoveryTurns:      -1,
	}

	if len(sc.Turns) == 0 {
		return RunResult{
			Score:       sentinel,
			ErrorType:   ErrInvalidScenario,
			ErrorDetail: "multi-turn scenario has no turns",
			DurationMs:  time.Since(start).Milliseconds(),
		}
	}

	initialGraph, err := loadGraph(cfg.GraphsRoot, sc.InitialGraphPath)
	if err != nil {
		return RunResult{
			Score:       sentinel,
			ErrorType:   ErrInvalidScenario,
			ErrorDetail: err.Error(),
			DurationMs:  time.Since(start).Milliseconds(),
		}
	}

	schema := schemas[sc.InputSchema]
	if schema == "" {
		schema = sc.InputSchema
	}

	currentGraph := initialGraph
	passCount := 0
	firstPassTurn := -1
	var f1Sum float64
	var lastGotResult ResultType
	var lastGotTools []string

	for i, turn := range sc.Turns {
		// Build a synthetic single-turn scenario for this turn so computeScore can reuse
		// existing gate logic.
		turnSc := sc
		turnSc.Expected = turn.Expected
		turnSc.UserPrompt = turn.UserPrompt
		turnSc.Turns = nil // prevent recursive multi-turn

		modifiedGraph, actions, execErr := agt.GenerateAndExecuteActions(ctx, currentGraph, schema, turn.UserPrompt)
		gotType, _ := classify(actions, execErr)

		turnScore := computeScore(turnSc, gotType, actions, modifiedGraph, cfg.GraphsRoot)

		if turnScore.PassedHardGate {
			passCount++
			if firstPassTurn < 0 {
				firstPassTurn = i + 1 // 1-indexed
			}
		}
		f1Sum += turnScore.ToolSelectionF1

		if modifiedGraph != nil {
			currentGraph = modifiedGraph
		}
		lastGotResult = gotType
		lastGotTools = toolNames(actions)

		log.Printf("  [mtu] %s turn %d/%d: result=%s gate=%v F1=%.2f",
			sc.ID, i+1, len(sc.Turns), gotType, turnScore.PassedHardGate, turnScore.ToolSelectionF1)
	}

	trajectoryReward := float64(passCount) / float64(len(sc.Turns))
	avgF1 := f1Sum / float64(len(sc.Turns))

	recoveryTurns := -1
	if sc.Category == "resilience_error_recovery" {
		recoveryTurns = firstPassTurn
	}

	return RunResult{
		GotResult: lastGotResult,
		GotTools:  lastGotTools,
		Score: RunScore{
			ResultTypeMatch:    passCount > 0,
			ToolSelectionF1:    avgF1,
			ParameterAccuracy:  -1,
			GraphIsoEquivalent: -1,
			JudgeScore:         -1,
			TrajectoryReward:   trajectoryReward,
			RobustnessScore:    -1,
			RecoveryTurns:      recoveryTurns,
			PassedHardGate:     trajectoryReward >= 0.5,
		},
		DurationMs: time.Since(start).Milliseconds(),
	}
}

// runRobustness runs up to cfg.PerturbCount perturbed variants of sc.UserPrompt and
// returns the fraction that pass their gate (RobustnessScore ∈ [0,1]).
//
// Returns -1 when robustness is not applicable (multi-turn scenario, PerturbCount==0).
func runRobustness(
	ctx context.Context,
	agt *agent.DecisionGraphAgent,
	sc Scenario,
	schemas map[string]string,
	cfg RunConfig,
) float64 {
	if cfg.PerturbCount == 0 || len(sc.Turns) > 0 {
		return -1
	}

	variants := perturb.All(sc.UserPrompt)
	if cfg.PerturbCount < len(variants) {
		variants = variants[:cfg.PerturbCount]
	}

	// Disable judge + recursion for perturbed runs to keep API cost bounded.
	innerCfg := cfg
	innerCfg.JudgeClient = nil
	innerCfg.PerturbCount = 0

	passCount := 0
	for i, v := range variants {
		pertSc := sc
		pertSc.UserPrompt = v.Prompt

		res := runOnce(ctx, agt, pertSc, schemas, innerCfg)
		if res.Score.PassedHardGate {
			passCount++
		}
		log.Printf("  [robust] %s %s: gate=%v", sc.ID, v.Name, res.Score.PassedHardGate)

		if i < len(variants)-1 && cfg.RateLimitMs > 0 {
			time.Sleep(time.Duration(cfg.RateLimitMs) * time.Millisecond)
		}
	}

	return float64(passCount) / float64(len(variants))
}
