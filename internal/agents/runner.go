package agents

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

type RunOptions struct {
	SkillName   string
	ContextJSON []byte
	Model       string // defaults to claude-sonnet-4-6
	MaxTokens   int
}

type RunResult struct {
	Output string
	Model  string
}

// Run invokes `claude --print` with a skill prompt and JSON context piped via stdin.
// The skill file is resolved from .claude/commands/<name>.md relative to the project root.
func Run(projectRoot string, opts RunOptions) (*RunResult, error) {
	skillPath := filepath.Join(projectRoot, ".claude", "commands", opts.SkillName+".md")
	skillContent, err := os.ReadFile(skillPath)
	if err != nil {
		return nil, fmt.Errorf("skill %q not found: %w", opts.SkillName, err)
	}

	model := opts.Model
	if model == "" {
		model = "claude-sonnet-4-6"
	}

	// Build the prompt: skill instructions + context block
	prompt := string(skillContent)
	if opts.ContextJSON != nil {
		prompt += "\n\n<context>\n" + string(opts.ContextJSON) + "\n</context>"
	}

	args := []string{"--print", "--model", model, "--dangerously-skip-permissions"}
	if opts.MaxTokens > 0 {
		args = append(args, "--max-tokens", fmt.Sprintf("%d", opts.MaxTokens))
	}

	cmd := exec.Command("claude", args...)
	cmd.Stdin = strings.NewReader(prompt)
	cmd.Stderr = os.Stderr

	var out bytes.Buffer
	cmd.Stdout = &out

	if err := cmd.Run(); err != nil {
		return nil, fmt.Errorf("agent %q failed: %w\n%s", opts.SkillName, err, out.String())
	}

	return &RunResult{Output: strings.TrimSpace(out.String()), Model: model}, nil
}

// RunAndParse runs an agent and unmarshals JSON from the output into dest.
// The agent output must be a JSON object (the skill prompt enforces this).
func RunAndParse(projectRoot string, opts RunOptions, dest any) error {
	result, err := Run(projectRoot, opts)
	if err != nil {
		return err
	}

	output := result.Output
	// Robustly extract JSON object `{...}` from the agent output
	firstBrace := strings.Index(output, "{")
	lastBrace := strings.LastIndex(output, "}")
	if firstBrace != -1 && lastBrace != -1 && lastBrace > firstBrace {
		output = output[firstBrace : lastBrace+1]
	} else {
		output = strings.TrimSpace(output)
	}

	if err := json.Unmarshal([]byte(output), dest); err != nil {
		return fmt.Errorf("failed to parse agent output as JSON: %w\noutput was:\n%s", err, result.Output)
	}
	return nil
}
