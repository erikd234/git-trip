package trip

import (
	"encoding/json"
	"errors"
	"os"
)

// State holds the current trip state
type State struct {
	Position       int    `json:"position"`        // Current commit index (1-based)
	TotalCommits   int    `json:"total_commits"`   // Total number of commits
	OriginalBranch string `json:"original_branch"` // Branch we started from
}

// ErrNotOnTrip indicates no trip is in progress
var ErrNotOnTrip = errors.New("no trip in progress - run 'git-trip' to start")

// LoadState loads the trip state from the state file
func LoadState() (*State, error) {
	path, err := GetStateFilePath()
	if err != nil {
		return nil, err
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, ErrNotOnTrip
		}
		return nil, err
	}

	var state State
	if err := json.Unmarshal(data, &state); err != nil {
		return nil, err
	}

	return &state, nil
}

// SaveState saves the trip state to the state file
func SaveState(state *State) error {
	path, err := GetStateFilePath()
	if err != nil {
		return err
	}

	data, err := json.MarshalIndent(state, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(path, data, 0644)
}

// DeleteState removes the state file
func DeleteState() error {
	path, err := GetStateFilePath()
	if err != nil {
		return err
	}
	return os.Remove(path)
}

// IsOnTrip checks if a trip is currently in progress
func IsOnTrip() bool {
	_, err := LoadState()
	return err == nil
}

// Trip manages the trip through git history
type Trip struct {
	state   *State
	commits []string
}

// NewTrip creates a new Trip instance
func NewTrip() (*Trip, error) {
	// Try to load state to get the original branch
	branch := ""
	if state, err := LoadState(); err == nil {
		branch = state.OriginalBranch
	}

	commits, err := GetCommitListForBranch(branch)
	if err != nil {
		return nil, err
	}

	if len(commits) == 0 {
		return nil, errors.New("no commits found in repository")
	}

	return &Trip{
		commits: commits,
	}, nil
}

// Start begins a new trip from the beginning
func (t *Trip) Start() error {
	branch := GetCurrentBranch()
	if branch == "detached" {
		// Try to load existing state to get original branch
		if state, err := LoadState(); err == nil {
			branch = state.OriginalBranch
		} else {
			branch = "main" // fallback
		}
	}

	t.state = &State{
		Position:       1,
		TotalCommits:   len(t.commits),
		OriginalBranch: branch,
	}

	if err := SaveState(t.state); err != nil {
		return err
	}

	return Checkout(t.commits[0])
}

// Next advances to the next commit (wrapping around)
func (t *Trip) Next() error {
	state, err := LoadState()
	if err != nil {
		return err
	}

	t.state = state
	t.state.Position++

	// Circular wrap
	if t.state.Position > len(t.commits) {
		t.state.Position = 1
	}

	if err := SaveState(t.state); err != nil {
		return err
	}

	return Checkout(t.commits[t.state.Position-1])
}

// Prev goes back to the previous commit (wrapping around)
func (t *Trip) Prev() error {
	state, err := LoadState()
	if err != nil {
		return err
	}

	t.state = state
	t.state.Position--

	// Circular wrap
	if t.state.Position < 1 {
		t.state.Position = len(t.commits)
	}

	if err := SaveState(t.state); err != nil {
		return err
	}

	return Checkout(t.commits[t.state.Position-1])
}

// Goto jumps to a specific commit number
func (t *Trip) Goto(position int) error {
	if position < 1 || position > len(t.commits) {
		return errors.New("invalid commit number")
	}

	state, err := LoadState()
	if err != nil {
		// Start a new trip if not on one
		branch := GetCurrentBranch()
		if branch == "detached" {
			branch = "main"
		}
		state = &State{
			TotalCommits:   len(t.commits),
			OriginalBranch: branch,
		}
	}

	state.Position = position
	t.state = state

	if err := SaveState(t.state); err != nil {
		return err
	}

	return Checkout(t.commits[position-1])
}

// Stop ends the trip and returns to the original branch
func (t *Trip) Stop() error {
	state, err := LoadState()
	if err != nil {
		return err
	}

	branch := state.OriginalBranch
	if branch == "" {
		branch = "main"
	}

	if err := Checkout(branch); err != nil {
		return err
	}

	return DeleteState()
}

// GetState returns the current state
func (t *Trip) GetState() (*State, error) {
	if t.state != nil {
		return t.state, nil
	}
	return LoadState()
}

// GetCurrentCommit returns the hash of the current commit
func (t *Trip) GetCurrentCommit() (string, error) {
	state, err := t.GetState()
	if err != nil {
		return "", err
	}
	if state.Position < 1 || state.Position > len(t.commits) {
		return "", errors.New("invalid position")
	}
	return t.commits[state.Position-1], nil
}

// GetTotalCommits returns the total number of commits
func (t *Trip) GetTotalCommits() int {
	return len(t.commits)
}
