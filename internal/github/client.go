package github

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os/exec"
	"strings"
)

// gh wraps the `gh` CLI. All GitHub operations go through it — no direct API calls.

func ListOpenIssues(repo string) ([]map[string]any, error) {
	out, err := gh("issue", "list", "--repo", repo, "--state", "open", "--json",
		"number,title,body,labels", "--limit", "100")
	if err != nil {
		return nil, err
	}
	var issues []map[string]any
	return issues, json.Unmarshal([]byte(out), &issues)
}

func CreateIssue(repo, title, body, issueType, priority string) (int, error) {
	labels := fmt.Sprintf("type:%s,priority:%s,nightshift", issueType, priority)
	out, err := gh("issue", "create",
		"--repo", repo,
		"--title", title,
		"--body", body,
		"--label", labels,
		"--json", "number",
	)
	if err != nil {
		return 0, err
	}
	var result struct{ Number int }
	return result.Number, json.Unmarshal([]byte(out), &result)
}

func CreatePR(repo, branch, base, title, body string) (int, string, error) {
	out, err := gh("pr", "create",
		"--repo", repo,
		"--head", branch,
		"--base", base,
		"--title", title,
		"--body", body,
		"--json", "number,url",
	)
	if err != nil {
		return 0, "", err
	}
	var result struct {
		Number int
		URL    string
	}
	return result.Number, result.URL, json.Unmarshal([]byte(out), &result)
}

func MergePR(repo string, prNumber int) error {
	_, err := gh("pr", "merge",
		"--repo", repo,
		fmt.Sprintf("%d", prNumber),
		"--squash",
		"--auto",
		"--delete-branch",
	)
	return err
}

func GetPRStatus(repo string, prNumber int) (string, error) {
	out, err := gh("pr", "view",
		"--repo", repo,
		fmt.Sprintf("%d", prNumber),
		"--json", "state,mergeable",
	)
	if err != nil {
		return "", err
	}
	var result struct {
		State     string
		Mergeable string
	}
	if err := json.Unmarshal([]byte(out), &result); err != nil {
		return "", err
	}
	return result.State, nil
}

func gh(args ...string) (string, error) {
	cmd := exec.Command("gh", args...)
	var out, errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("gh %s: %w\n%s", strings.Join(args, " "), err, errBuf.String())
	}
	return strings.TrimSpace(out.String()), nil
}
