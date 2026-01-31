# Git Trip

Walk through any git repository's history commit by commit in a circular fashion.

## Installation

```bash
go install github.com/erikdahl/git-trip@latest
```

Or build from source:

```bash
git clone https://github.com/erikdahl/git-trip
cd git-trip
go install .
```

## Usage

Navigate to any git repository and run:

```bash
# Start the trip (goes to first commit) or advance to next commit
git-trip

# Go back to previous commit
git-trip prev

# Jump to a specific commit number
git-trip goto 50

# See current position without advancing
git-trip status

# Return to your original branch
git-trip stop
```

## Features

- **Circular navigation**: After the last commit, wraps back to the first
- **Auto-build**: Automatically detects and builds Go, Node, and Rust projects
- **State persistence**: Remembers your position across terminal sessions
- **Clean output**: Shows commit info, changed files, and build status

## How It Works

1. When you run `git-trip` in a git repo, it saves your current branch and checks out the first commit
2. Each subsequent `git-trip` advances to the next commit
3. When you reach the last commit, running `git-trip` again wraps back to the first
4. Run `git-trip stop` to return to your original branch

State is stored in a `.git-trip` file in the repository root (add this to your global gitignore).

## Example

```
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  📍 Commit 23 of 264
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

  f97bf22  hacky-whacky UCI implementation
  📅 2025-01-05  |  👤 Paul Sonkoly

  Files:
    + uci/uci.go
    ~ main.go

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━

  🔨 Building (go)...
  ✅ Build successful!

━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
  Run git-trip again for the next commit
  Run git-trip stop to return to your branch
━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━
```

## License

MIT
