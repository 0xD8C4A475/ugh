# `ugh`

> When error messages make no sense, pipe them through `ugh`.

[![Go](https://img.shields.io/badge/Go-1.21+-00ADD8?logo=go)](https://go.dev)
[![Patterns](https://img.shields.io/badge/patterns-250+-blueviolet)]()
[![Dependencies](https://img.shields.io/badge/dependencies-zero-brightgreen)]()
[![Platforms](https://img.shields.io/badge/platforms-linux%20%7C%20macOS%20%7C%20windows-lightgrey)]()

A universal CLI error message explainer. 250+ hand-curated patterns for 16 tools. No AI, no API calls, no internet needed. Single binary, zero dependencies.

---

## Demo

**Before:**
```
$ gcc main.c
/usr/bin/ld: /tmp/ccxyz.o: in function `main':
main.c:(.text+0x15): undefined reference to `pthread_create'
collect2: error: ld returned 1 exit status
```

**After:**
```
$ gcc main.c 2>&1 | ugh

 ╭─ gcc · undefined reference to symbol ─────────────────────────╮
 │                                                                │
 │  WHAT  The linker can't find the implementation of a function  │
 │        you're calling.                                         │
 │                                                                │
 │  WHY   You forgot to link a library or compile a source file.  │
 │                                                                │
 │  FIX   $ gcc main.c -lpthread                                  │
 │                                                                │
 │  DOC   https://gcc.gnu.org/onlinedocs/gcc/Link-Options.html   │
 │                                                                │
 ╰────────────────────────────────────────────────────────────────╯
```

**Python:**
```
$ python3 script.py 2>&1 | ugh
```

**npm:**
```
$ npm install 2>&1 | ugh
```

**Git:**
```
$ git push origin main 2>&1 | ugh
```

---

## Install

```bash
# Go (any platform)
go install github.com/0xD8C4A475/ugh@latest

# Homebrew (macOS/Linux)
brew tap 0xD8C4A475/tap && brew install ugh

# Arch Linux (AUR)
yay -S ugh

# Manual download
# → https://github.com/0xD8C4A475/ugh/releases/latest
```

### Build from source
```bash
git clone https://github.com/0xD8C4A475/ugh.git
cd ugh
go build -o ugh .
```

## Usage

```bash
# Pipe any error output
$ gcc main.c 2>&1 | ugh
$ npm install 2>&1 | ugh
$ docker build . 2>&1 | ugh
$ python script.py 2>&1 | ugh
$ cargo build 2>&1 | ugh
$ git rebase main 2>&1 | ugh
$ kubectl get pods 2>&1 | ugh

# Options
ugh --list         # list all supported tools
ugh --tool gcc     # force a specific tool (skip auto-detect)
ugh --json         # output as JSON
ugh --no-color     # disable colors
ugh --stats        # show pattern database stats
ugh --version      # show version
```

---

## Supported Tools & Pattern Count

| Tool | Patterns | Tool | Patterns |
|------|----------|------|----------|
| GCC/G++ | 38 | Docker | 15 |
| Clang | 15 | Git | 19 |
| Python | 29 | Kubernetes | 10 |
| pip | 8 | Java/JVM | 14 |
| Node.js/npm | 20 | TypeScript | 12 |
| Rust/Cargo | 15 | CMake | 7 |
| Go | 13 | Make | 8 |
| Linux/Shell | 16 | Network | 11 |

**Total: 250 patterns across 16 tools**

---

## How It Works

- **No AI, no API calls, no internet needed** — works completely offline
- 250+ hand-curated regex patterns compiled into the binary
- Auto-detects which tool produced the error
- Returns the top 1-3 matches sorted by confidence
- Single binary, zero runtime dependencies
- Pattern database generated with Claude Code (Opus)

---

## Philosophy

> "Every error message was written by a developer who already understood the problem.
> `ugh` translates them for the rest of us."

---

## Cross-compile

Build for all platforms:

```bash
make cross-compile
```

Produces binaries in `dist/`:
- `ugh-linux-amd64`
- `ugh-linux-arm64`
- `ugh-darwin-amd64`
- `ugh-darwin-arm64`
- `ugh-windows-amd64.exe`

---

## Contributing

Adding a new pattern is easy — just add a struct to the right file:

```go
{
    Tool:       "mytool",
    ID:         "mytool-error-name",
    Regex:      `the regex to match`,
    Title:      "short title",
    Explain:    "What the error means in plain English.",
    Why:        "Why this commonly happens.",
    Fix:        "Exact fix:\n$ command to run",
    DocURL:     "https://docs.example.com",
    Confidence: 0.90,
    Examples:   []string{"an actual error message this matches"},
}
```

Then run `go test ./...` to make sure it works.

---

> Built with Claude Code (Opus). Part of the tools-built-by-AI series.
