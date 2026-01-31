package trip

import (
	"os"
	"os/exec"
	"path/filepath"
)

// ProjectType represents the type of project detected
type ProjectType string

const (
	ProjectGo      ProjectType = "go"
	ProjectNode    ProjectType = "node"
	ProjectRust    ProjectType = "rust"
	ProjectUnknown ProjectType = "unknown"
)

// DetectProject detects the type of project in the current directory
func DetectProject() ProjectType {
	root, err := GetRepoRoot()
	if err != nil {
		return ProjectUnknown
	}

	// Check for Go project
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
		return ProjectGo
	}

	// Check for Node project
	if _, err := os.Stat(filepath.Join(root, "package.json")); err == nil {
		return ProjectNode
	}

	// Check for Rust project
	if _, err := os.Stat(filepath.Join(root, "Cargo.toml")); err == nil {
		return ProjectRust
	}

	return ProjectUnknown
}

// BuildResult holds the result of a build attempt
type BuildResult struct {
	Success bool
	Output  string
	Error   string
}

// Build attempts to build the project
func Build() *BuildResult {
	projectType := DetectProject()

	switch projectType {
	case ProjectGo:
		return buildGo()
	case ProjectNode:
		return buildNode()
	case ProjectRust:
		return buildRust()
	default:
		return &BuildResult{
			Success: false,
			Error:   "unknown project type - no build attempted",
		}
	}
}

func buildGo() *BuildResult {
	root, err := GetRepoRoot()
	if err != nil {
		return &BuildResult{Success: false, Error: err.Error()}
	}

	cmd := exec.Command("go", "build", "-o", "git-trip-build", ".")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	result := &BuildResult{
		Output: string(out),
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
	} else {
		result.Success = true
		// Clean up the binary
		os.Remove(filepath.Join(root, "git-trip-build"))
	}

	return result
}

func buildNode() *BuildResult {
	root, err := GetRepoRoot()
	if err != nil {
		return &BuildResult{Success: false, Error: err.Error()}
	}

	// Check if node_modules exists, if not suggest npm install
	if _, err := os.Stat(filepath.Join(root, "node_modules")); os.IsNotExist(err) {
		return &BuildResult{
			Success: false,
			Error:   "node_modules not found - run 'npm install' first",
		}
	}

	// Try npm run build
	cmd := exec.Command("npm", "run", "build")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	result := &BuildResult{
		Output: string(out),
	}

	if err != nil {
		result.Success = false
		result.Error = "build script may not exist or failed"
	} else {
		result.Success = true
	}

	return result
}

func buildRust() *BuildResult {
	root, err := GetRepoRoot()
	if err != nil {
		return &BuildResult{Success: false, Error: err.Error()}
	}

	cmd := exec.Command("cargo", "build")
	cmd.Dir = root
	out, err := cmd.CombinedOutput()

	result := &BuildResult{
		Output: string(out),
	}

	if err != nil {
		result.Success = false
		result.Error = err.Error()
	} else {
		result.Success = true
	}

	return result
}
