package cmd

import (
	"fmt"
	"os"
	"strconv"
	"strings"

	"github.com/erikdahl/git-trip/trip"
)

const (
	colorReset  = "\033[0m"
	colorBold   = "\033[1m"
	colorDim    = "\033[2m"
	colorGreen  = "\033[32m"
	colorYellow = "\033[33m"
	colorBlue   = "\033[34m"
	colorCyan   = "\033[36m"
	colorRed    = "\033[31m"
)

// Execute runs the CLI
func Execute() {
	if len(os.Args) < 2 {
		// No args - advance or start
		runNext()
		return
	}

	switch os.Args[1] {
	case "stop":
		runStop()
	case "status":
		runStatus()
	case "goto":
		if len(os.Args) < 3 {
			fmt.Println("Usage: git-trip goto <commit-number>")
			os.Exit(1)
		}
		runGoto(os.Args[2])
	case "prev":
		runPrev()
	case "help", "-h", "--help":
		printHelp()
	default:
		fmt.Printf("Unknown command: %s\n", os.Args[1])
		printHelp()
		os.Exit(1)
	}
}

func runNext() {
	if !trip.IsGitRepo() {
		fmt.Println("Error: not in a git repository")
		os.Exit(1)
	}

	t, err := trip.NewTrip()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	onTrip := trip.IsOnTrip()

	if !onTrip {
		// Start a new trip
		fmt.Println()
		fmt.Printf("%s🚀 Starting your trip through git history!%s\n", colorBold, colorReset)
		fmt.Printf("   %d commits to explore\n", t.GetTotalCommits())
		fmt.Println()

		if err := t.Start(); err != nil {
			fmt.Printf("Error starting trip: %v\n", err)
			os.Exit(1)
		}
	} else {
		// Advance to next commit
		if err := t.Next(); err != nil {
			fmt.Printf("Error advancing: %v\n", err)
			os.Exit(1)
		}
	}

	printCurrentCommit(t)
}

func runPrev() {
	if !trip.IsGitRepo() {
		fmt.Println("Error: not in a git repository")
		os.Exit(1)
	}

	t, err := trip.NewTrip()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := t.Prev(); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	printCurrentCommit(t)
}

func runStop() {
	if !trip.IsGitRepo() {
		fmt.Println("Error: not in a git repository")
		os.Exit(1)
	}

	t, err := trip.NewTrip()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if err := t.Stop(); err != nil {
		fmt.Printf("Error stopping trip: %v\n", err)
		os.Exit(1)
	}

	fmt.Println()
	fmt.Printf("%s🏁 Trip complete! Back on original branch.%s\n", colorBold, colorReset)
	fmt.Println()
}

func runStatus() {
	if !trip.IsGitRepo() {
		fmt.Println("Error: not in a git repository")
		os.Exit(1)
	}

	if !trip.IsOnTrip() {
		fmt.Println("Not on a trip. Run 'git-trip' to start.")
		return
	}

	t, err := trip.NewTrip()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	printCurrentCommit(t)
}

func runGoto(arg string) {
	if !trip.IsGitRepo() {
		fmt.Println("Error: not in a git repository")
		os.Exit(1)
	}

	position, err := strconv.Atoi(arg)
	if err != nil {
		fmt.Printf("Error: invalid commit number '%s'\n", arg)
		os.Exit(1)
	}

	t, err := trip.NewTrip()
	if err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	if position < 1 || position > t.GetTotalCommits() {
		fmt.Printf("Error: commit number must be between 1 and %d\n", t.GetTotalCommits())
		os.Exit(1)
	}

	if err := t.Goto(position); err != nil {
		fmt.Printf("Error: %v\n", err)
		os.Exit(1)
	}

	printCurrentCommit(t)
}

func printCurrentCommit(t *trip.Trip) {
	state, err := t.GetState()
	if err != nil {
		fmt.Printf("Error getting state: %v\n", err)
		return
	}

	hash, err := t.GetCurrentCommit()
	if err != nil {
		fmt.Printf("Error getting commit: %v\n", err)
		return
	}

	info, err := trip.GetCommitInfo(hash)
	if err != nil {
		fmt.Printf("Error getting commit info: %v\n", err)
		return
	}

	// Header
	line := strings.Repeat("━", 70)
	fmt.Println(line)
	fmt.Printf("  %s📍 Commit %d of %d%s", colorBold, state.Position, state.TotalCommits, colorReset)

	// Show wrap indicator if at boundary
	switch state.Position {
	case 1:
		fmt.Printf("  %s(start)%s", colorDim, colorReset)
	case state.TotalCommits:
		fmt.Printf("  %s(end - next wraps to start)%s", colorDim, colorReset)
	}
	fmt.Println()
	fmt.Println(line)
	fmt.Println()

	// Commit info
	fmt.Printf("  %s%s%s  %s\n", colorCyan, info.ShortHash, colorReset, info.Message)
	fmt.Printf("  %s📅 %s  |  👤 %s%s\n", colorDim, info.Date, info.Author, colorReset)
	fmt.Println()

	// Files changed
	if len(info.FilesChanged) > 0 {
		fmt.Printf("  %sFiles:%s\n", colorDim, colorReset)
		maxFiles := 10
		for i, f := range info.FilesChanged {
			if i >= maxFiles {
				fmt.Printf("    %s... and %d more%s\n", colorDim, len(info.FilesChanged)-maxFiles, colorReset)
				break
			}
			var icon string
			var color string
			switch f.Status {
			case "A":
				icon = "+"
				color = colorGreen
			case "M":
				icon = "~"
				color = colorYellow
			case "D":
				icon = "-"
				color = colorRed
			default:
				icon = "?"
				color = colorDim
			}
			fmt.Printf("    %s%s %s%s\n", color, icon, f.Path, colorReset)
		}
		fmt.Println()
	}

	fmt.Println(line)

	// Build
	fmt.Println()
	projectType := trip.DetectProject()
	if projectType != trip.ProjectUnknown {
		fmt.Printf("  🔨 Building (%s)...\n", projectType)
		result := trip.Build()
		if result.Success {
			fmt.Printf("  %s✅ Build successful!%s\n", colorGreen, colorReset)
		} else {
			fmt.Printf("  %s⚠️  Build failed%s", colorYellow, colorReset)
			if result.Error != "" {
				fmt.Printf(" %s(%s)%s", colorDim, result.Error, colorReset)
			}
			fmt.Println()
		}
	} else {
		fmt.Printf("  %s(no recognized build system)%s\n", colorDim, colorReset)
	}

	fmt.Println()
	fmt.Println(line)
	fmt.Printf("  Run %sgit-trip%s again for the next commit\n", colorBold, colorReset)
	fmt.Printf("  Run %sgit-trip stop%s to return to your branch\n", colorBold, colorReset)
	fmt.Println(line)
}

func printHelp() {
	fmt.Println()
	fmt.Printf("%sGit Trip%s - Walk through git history commit by commit\n", colorBold, colorReset)
	fmt.Println()
	fmt.Println("Usage:")
	fmt.Println("  git-trip           Start trip or advance to next commit")
	fmt.Println("  git-trip prev      Go back to previous commit")
	fmt.Println("  git-trip stop      Return to original branch")
	fmt.Println("  git-trip status    Show current position without advancing")
	fmt.Println("  git-trip goto N    Jump to commit number N")
	fmt.Println("  git-trip help      Show this help")
	fmt.Println()
	fmt.Println("The trip is circular - after the last commit, it wraps to the first!")
	fmt.Println()
}
