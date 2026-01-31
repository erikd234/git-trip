package trip

import (
	"os/exec"
	"path/filepath"
	"strings"
)

// GetRepoRoot returns the root directory of the current git repository
func GetRepoRoot() (string, error) {
	cmd := exec.Command("git", "rev-parse", "--show-toplevel")
	out, err := cmd.Output()
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(string(out)), nil
}

// GetCurrentBranch returns the current branch name, or "detached" if in detached HEAD state
func GetCurrentBranch() string {
	cmd := exec.Command("git", "rev-parse", "--abbrev-ref", "HEAD")
	out, err := cmd.Output()
	if err != nil {
		return "detached"
	}
	branch := strings.TrimSpace(string(out))
	if branch == "HEAD" {
		return "detached"
	}
	return branch
}

// GetCommitList returns all commits in chronological order (oldest first)
// Uses the specified branch, or auto-detects main/master
func GetCommitList() ([]string, error) {
	return GetCommitListForBranch("")
}

// GetCommitListForBranch returns commits for a specific branch (oldest first)
func GetCommitListForBranch(branch string) ([]string, error) {
	if branch == "" {
		branch = detectDefaultBranch()
	}

	// Use rev-list with the branch ref to get linear history
	cmd := exec.Command("git", "rev-list", "--reverse", branch)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	if len(lines) == 1 && lines[0] == "" {
		return []string{}, nil
	}
	return lines, nil
}

// detectDefaultBranch finds the main branch (main or master)
func detectDefaultBranch() string {
	// Try main first
	cmd := exec.Command("git", "rev-parse", "--verify", "main")
	if cmd.Run() == nil {
		return "main"
	}
	// Fall back to master
	cmd = exec.Command("git", "rev-parse", "--verify", "master")
	if cmd.Run() == nil {
		return "master"
	}
	// Last resort: use HEAD
	return "HEAD"
}

// Checkout checks out the given commit or branch
func Checkout(ref string) error {
	cmd := exec.Command("git", "checkout", ref)
	cmd.Stdout = nil
	cmd.Stderr = nil
	return cmd.Run()
}

// CommitInfo holds information about a commit
type CommitInfo struct {
	Hash         string
	ShortHash    string
	Message      string
	Date         string
	Author       string
	FilesChanged []FileChange
}

// FileChange represents a file changed in a commit
type FileChange struct {
	Status string // A = added, M = modified, D = deleted
	Path   string
}

// GetCommitInfo returns detailed information about a commit
func GetCommitInfo(hash string) (*CommitInfo, error) {
	info := &CommitInfo{Hash: hash}

	// Get short hash
	cmd := exec.Command("git", "log", "-1", "--format=%h", hash)
	out, err := cmd.Output()
	if err != nil {
		return nil, err
	}
	info.ShortHash = strings.TrimSpace(string(out))

	// Get message
	cmd = exec.Command("git", "log", "-1", "--format=%s", hash)
	out, err = cmd.Output()
	if err != nil {
		return nil, err
	}
	info.Message = strings.TrimSpace(string(out))

	// Get date
	cmd = exec.Command("git", "log", "-1", "--format=%cs", hash)
	out, err = cmd.Output()
	if err != nil {
		return nil, err
	}
	info.Date = strings.TrimSpace(string(out))

	// Get author
	cmd = exec.Command("git", "log", "-1", "--format=%an", hash)
	out, err = cmd.Output()
	if err != nil {
		return nil, err
	}
	info.Author = strings.TrimSpace(string(out))

	// Get changed files
	cmd = exec.Command("git", "diff-tree", "--no-commit-id", "--name-status", "-r", hash)
	out, err = cmd.Output()
	if err != nil {
		return nil, err
	}

	lines := strings.Split(strings.TrimSpace(string(out)), "\n")
	for _, line := range lines {
		if line == "" {
			continue
		}
		parts := strings.SplitN(line, "\t", 2)
		if len(parts) == 2 {
			info.FilesChanged = append(info.FilesChanged, FileChange{
				Status: parts[0],
				Path:   parts[1],
			})
		}
	}

	return info, nil
}

// IsGitRepo checks if the current directory is inside a git repository
func IsGitRepo() bool {
	cmd := exec.Command("git", "rev-parse", "--git-dir")
	return cmd.Run() == nil
}

// GetStateFilePath returns the path to the state file in the repo root
func GetStateFilePath() (string, error) {
	root, err := GetRepoRoot()
	if err != nil {
		return "", err
	}
	return filepath.Join(root, ".git-trip"), nil
}
