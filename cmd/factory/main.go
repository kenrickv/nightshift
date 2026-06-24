package main

import (
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/brillio/nightshift/internal/pipeline"
	"github.com/brillio/nightshift/internal/state"
	"github.com/google/uuid"
	"github.com/spf13/cobra"
)

var (
	flagRepo        string
	flagStateFile   string
	flagProjectRoot string
	flagResume      bool
)

func main() {
	root := &cobra.Command{
		Use:   "factory",
		Short: "Nightshift — AI agent assembly line orchestrator",
	}

	run := &cobra.Command{
		Use:   "run",
		Short: "Run the full pipeline",
		RunE:  runPipeline,
	}
	run.Flags().StringVar(&flagRepo, "repo", "", "GitHub repo (owner/name)")
	run.Flags().StringVar(&flagStateFile, "state", "factory-state.json", "Path to state file")
	run.Flags().StringVar(&flagProjectRoot, "project", ".", "Path to target project root")
	run.Flags().BoolVar(&flagResume, "resume", false, "Resume from existing state file")
	run.MarkFlagRequired("repo")

	intake := &cobra.Command{
		Use:   "intake",
		Short: "Rewrite and classify a raw issue before filing",
		RunE:  runIntake,
	}
	intake.Flags().StringVar(&flagRepo, "repo", "", "GitHub repo (owner/name)")
	intake.Flags().StringVar(&flagProjectRoot, "project", ".", "Path to target project root")
	intake.MarkFlagRequired("repo")

	status := &cobra.Command{
		Use:   "status",
		Short: "Print current pipeline status",
		RunE:  runStatus,
	}
	status.Flags().StringVar(&flagStateFile, "state", "factory-state.json", "Path to state file")

	root.AddCommand(run, intake, status)
	if err := root.Execute(); err != nil {
		os.Exit(1)
	}
}

func runPipeline(cmd *cobra.Command, args []string) error {
	absRoot, err := filepath.Abs(flagProjectRoot)
	if err != nil {
		return err
	}

	var s *state.RunState

	if flagResume {
		s, err = state.Load(flagStateFile)
		if err != nil {
			return fmt.Errorf("cannot resume: %w", err)
		}
		fmt.Printf("[nightshift] Resuming from stage: %s\n", s.Stage)
	} else {
		s = &state.RunState{
			RunID:     uuid.New().String(),
			Repo:      flagRepo,
			Stage:     state.StageDevOpsTriage,
			CreatedAt: time.Now(),
			UpdatedAt: time.Now(),
		}
		if err := s.Save(flagStateFile); err != nil {
			return err
		}
		fmt.Printf("[nightshift] Starting new run: %s\n", s.RunID)
	}

	runner := &pipeline.Runner{
		ProjectRoot: absRoot,
		StateFile:   flagStateFile,
		State:       s,
	}

	for s.Stage != state.StageDone {
		if err := runner.RunStage(s.Stage); err != nil {
			fmt.Fprintf(os.Stderr, "[nightshift] Stage %s failed: %v\n", s.Stage, err)
			fmt.Fprintf(os.Stderr, "State saved to %s — fix and re-run with --resume\n", flagStateFile)
			os.Exit(1)
		}
	}

	fmt.Printf("\n[nightshift] Pipeline complete. Run ID: %s\n", s.RunID)
	return nil
}

func runIntake(cmd *cobra.Command, args []string) error {
	absRoot, err := filepath.Abs(flagProjectRoot)
	if err != nil {
		return err
	}

	fmt.Print("Describe the issue (press Enter twice when done):\n> ")

	var body string
	var line string
	for {
		fmt.Scanln(&line)
		if line == "" && body != "" {
			break
		}
		body += line + "\n"
	}

	_ = absRoot
	fmt.Printf("TODO: invoke issue-intake skill with body:\n%s\n", body)
	return nil
}

func runStatus(cmd *cobra.Command, args []string) error {
	s, err := state.Load(flagStateFile)
	if err != nil {
		return err
	}
	fmt.Printf("Run:     %s\n", s.RunID)
	fmt.Printf("Repo:    %s\n", s.Repo)
	fmt.Printf("Stage:   %s\n", s.Stage)
	fmt.Printf("Groups:  %d\n", len(s.TaskGroups))
	fmt.Printf("Issues:  %d\n", len(s.Issues))
	if len(s.Verdicts) > 0 {
		pass, fail := 0, 0
		for _, v := range s.Verdicts {
			if v.Pass {
				pass++
			} else {
				fail++
			}
		}
		fmt.Printf("Verdicts: %d pass / %d fail\n", pass, fail)
	}
	return nil
}
