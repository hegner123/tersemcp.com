package main

type Example struct {
	Title       string
	Problem     string
	ProblemLang string
	Command     string
	Output      string
	OutputLang  string
}

type Stat struct {
	Label string
	Value string
}

type Tool struct {
	Slug        string
	Name        string
	Tagline     string
	Description string
	Language    string
	Category    string
	GitHubURL   string
	Features    []string
	Examples    []Example
	Stats       []Stat
	InstallCmd  string
}

func AllTools() []Tool {
	return []Tool{
		{
			Slug:        "checkfor",
			Name:        "checkfor",
			Tagline:     "Non-recursive multi-directory search",
			Description: "Search files across multiple directories with compact JSON output. Designed for AI-optimized, token-efficient verification during refactoring workflows.",
			Language:    "Go",
			Category:    "Search & Replace",
			GitHubURL:   "https://github.com/hegner123/checkfor",
			Features: []string{
				"Multi-directory search in single-depth scans",
				"Compact JSON output  - 41% smaller than pretty-printed",
				"Per-directory results with relative paths",
				"Exclude filtering with statistics",
				"File extension, case-insensitive, and whole-word matching",
				"Context lines before/after matches",
				"Multi-line search via \\n in search string",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Verifying a refactor across packages",
					Problem:     "# Using grep  - verbose, unstructured, token-heavy\n$ grep -rn \"oldFunctionName\" ./pkg/handlers ./pkg/models ./pkg/services\n./pkg/handlers/user.go:42:  result := oldFunctionName()\n./pkg/handlers/user.go:87:  // calls oldFunctionName for processing\n./pkg/handlers/auth.go:15:  oldFunctionName(ctx)\n./pkg/models/user.go:23:  return oldFunctionName(db)\n./pkg/services/notify.go:56:  oldFunctionName(msg)",
					ProblemLang: "bash",
					Command:     "checkfor --cli --dir \"./pkg/handlers,./pkg/models,./pkg/services\" --search \"oldFunctionName\" --ext .go",
					Output:      "{\"directories\":[{\"dir\":\"./pkg/handlers\",\"matches_found\":3,\"files\":[{\"path\":\"user.go\",\"matches\":[{\"line\":42,\"content\":\"  result := oldFunctionName()\"},{\"line\":87,\"content\":\"  // calls oldFunctionName for processing\"}]},{\"path\":\"auth.go\",\"matches\":[{\"line\":15,\"content\":\"  oldFunctionName(ctx)\"}]}]},{\"dir\":\"./pkg/models\",\"matches_found\":1,\"files\":[{\"path\":\"user.go\",\"matches\":[{\"line\":23,\"content\":\"  return oldFunctionName(db)\"}]}]},{\"dir\":\"./pkg/services\",\"matches_found\":1,\"files\":[{\"path\":\"notify.go\",\"matches\":[{\"line\":56,\"content\":\"  oldFunctionName(msg)\"}]}]}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Token reduction vs Read tool", Value: "95%"},
				{Label: "Token reduction vs Grep tool", Value: "77%"},
				{Label: "Compact JSON savings", Value: "41%"},
				{Label: "Path data reduction (relative paths)", Value: "68%"},
				{Label: "Response time improvement", Value: "3-5x faster"},
			},
			InstallCmd: "go install github.com/hegner123/checkfor@latest",
		},
		{
			Slug:        "repfor",
			Name:        "repfor",
			Tagline:     "Safe multi-file string replacement",
			Description: "Search and replace strings across directories with exact matching only  - no regex. Dry-run preview, exclude filters, and compact summary output. Built for systematic refactoring.",
			Language:    "Go",
			Category:    "Search & Replace",
			GitHubURL:   "https://github.com/hegner123/repfor",
			Features: []string{
				"Exact string matching only  - no regex accidents",
				"Dry-run mode to preview changes before applying",
				"Multi-directory and recursive scanning",
				"File mode for targeting specific files by path",
				"Multi-line search and replace via \\n",
				"Exclude filtering to prevent unwanted replacements",
				"Whole-word matching to avoid partial hits",
				"Atomic writes  - temp file + rename prevents data loss",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Renaming a function across a codebase",
					Problem:     "# Manual approach: open each file, find/replace, hope you didn't miss one\n# Or use sed  - risk regex side effects\n$ sed -i 's/oldFunc/newFunc/g' ./pkg/**/*.go\n# Did \"oldFuncHelper\" just become \"newFuncHelper\"?\n# Did \"myOldFunc\" become \"myNewFunc\"?\n# No summary. No dry-run. No safety net.",
					ProblemLang: "bash",
					Command:     "repfor --cli --dir \"./pkg/handlers,./pkg/models\" --search \"oldFunc\" --replace \"newFunc\" --ext .go --whole-word --dry-run",
					Output:      "{\"directories\":[{\"dir\":\"./pkg/handlers\",\"files_modified\":2,\"lines_changed\":5,\"total_replacements\":8,\"files\":[{\"path\":\"user.go\",\"lines_changed\":3,\"replacements\":5},{\"path\":\"auth.go\",\"lines_changed\":2,\"replacements\":3}]},{\"dir\":\"./pkg/models\",\"files_modified\":1,\"lines_changed\":2,\"total_replacements\":3,\"files\":[{\"path\":\"user.go\",\"lines_changed\":2,\"replacements\":3}]}],\"dry_run\":true}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Safety", Value: "No regex  - exact string matching only"},
				{Label: "Atomic writes", Value: "Zero data loss on write failures"},
				{Label: "Workflow", Value: "checkfor -> dry_run -> apply -> verify"},
			},
			InstallCmd: "go install github.com/hegner123/repfor@latest",
		},
		{
			Slug:        "stump",
			Name:        "stump",
			Tagline:     "Token-efficient directory tree",
			Description: "High-performance directory tree visualization optimized for LLM consumption. 50%+ token reduction over standard tree tools through compact JSON format.",
			Language:    "Zig",
			Category:    "File System",
			GitHubURL:   "https://github.com/hegner123/stump",
			Features: []string{
				"50%+ token reduction vs tree command",
				"Configurable depth and smart filtering",
				"Include/exclude by extension or glob pattern",
				"Symlink detection with optional cycle-safe following",
				"Large directory safeguards",
				"Dual output: stdout with token limits or file mode",
				"Optional performance metrics",
			},
			Examples: []Example{
				{
					Title:       "The Problem: tree output is verbose and token-heavy",
					Problem:     "$ tree src/\nsrc/\n├── main.zig\n├── lib\n│   ├── util.zig\n│   ├── config.zig\n│   └── types.zig\n├── test\n│   ├── unit\n│   │   ├── test_util.zig\n│   │   └── test_config.zig\n│   └── integration\n│       └── test_e2e.zig\n└── build.zig\n\n4 directories, 7 files\n\n# ASCII art connectors, repeated indentation,\n# summary line  - all waste tokens for an LLM.",
					ProblemLang: "bash",
					Command:     "stump src/ -d 3",
					Output:      "{\"root\":\"src\",\"depth\":3,\"stats\":{\"dirs\":4,\"files\":7,\"filtered\":0,\"symlinks\":0},\"tree\":[{\"path\":\"main.zig\",\"type\":\"f\",\"size\":1024},{\"path\":\"lib\",\"type\":\"d\"},{\"path\":\"lib/util.zig\",\"type\":\"f\",\"size\":512},{\"path\":\"lib/config.zig\",\"type\":\"f\",\"size\":384},{\"path\":\"lib/types.zig\",\"type\":\"f\",\"size\":256},{\"path\":\"test\",\"type\":\"d\"},{\"path\":\"test/unit\",\"type\":\"d\"},{\"path\":\"test/unit/test_util.zig\",\"type\":\"f\",\"size\":768},{\"path\":\"test/unit/test_config.zig\",\"type\":\"f\",\"size\":640},{\"path\":\"test/integration\",\"type\":\"d\"},{\"path\":\"test/integration/test_e2e.zig\",\"type\":\"f\",\"size\":1280},{\"path\":\"build.zig\",\"type\":\"f\",\"size\":4096}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Token reduction (small projects, ~100 files)", Value: "60%"},
				{Label: "Token reduction (medium projects, ~1K files)", Value: "55%"},
				{Label: "Token reduction (large projects, 10K+ files)", Value: "50%+"},
				{Label: "Traversal speed (10K files)", Value: "< 1 second"},
			},
			InstallCmd: "zig build -Doptimize=ReleaseFast",
		},
		{
			Slug:        "webfetch-clean",
			Name:        "webfetch-clean",
			Tagline:     "Web fetcher with 90-96% token savings",
			Description: "Fetch web pages, strip clutter (ads, scripts, navigation), and output clean Markdown or HTML. Provides 90-96% token cost savings compared to raw HTML fetching.",
			Language:    "Go",
			Category:    "Web & Content",
			GitHubURL:   "https://github.com/hegner123/webfetch-clean",
			Features: []string{
				"Triple-mode: CLI, stdio MCP server, or HTTP server",
				"Multi-pass HTML cleaning removes ads, scripts, nav, sidebars, popups",
				"Output as Markdown or HTML",
				"Screenshot capture via headless browser",
				"JavaScript-rendered page support via go-rod",
				"Docker deployment with Caddy reverse proxy",
				"File token auth for HTTP mode",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Raw HTML wastes thousands of tokens",
					Problem:     "# Claude's built-in WebFetch returns the entire raw HTML\n# A typical documentation page:\n#   - 100KB raw HTML\n#   - ~25,000 tokens consumed\n#   - 80% is scripts, styles, nav, ads, tracking\n\n# You pay for ALL of it as input tokens:\n# 25,000 tokens x $0.003/1K = $0.075 per page\n# 100 pages/day = $7.50/day = $225/month",
					ProblemLang: "bash",
					Command:     "webfetch-clean --cli --url https://go.dev/doc/effective_go",
					Output:      "# Effective Go\n\n## Introduction\n\nGo is a new language. Although it borrows ideas from\nexisting languages, it has unusual properties that make\neffective Go programs different in character from programs\nwritten in its relatives...\n\n## Formatting\n\nFormatting issues are the most contentious but the least\nconsequential...\n\n<!-- Clean markdown output: ~1,000 tokens instead of ~25,000 -->",
					OutputLang:  "markdown",
				},
			},
			Stats: []Stat{
				{Label: "Token savings (simple page, 10KB)", Value: "93% (~2,334 tokens saved)"},
				{Label: "Token savings (docs page, 100KB)", Value: "96% (~23,987 tokens saved)"},
				{Label: "Monthly savings (100 pages/day)", Value: "$432/month"},
				{Label: "Annual savings", Value: "~$5,184"},
			},
			InstallCmd: "go install github.com/hegner123/webfetch-clean@latest",
		},
		{
			Slug:        "shakespeare",
			Name:        "shakespeare",
			Tagline:     "Headless browser automation",
			Description: "Browser automation via Playwright for navigating pages, taking screenshots, executing JavaScript, inspecting CSS, and testing responsive layouts. Persistent browser instance across tool calls.",
			Language:    "Node.js",
			Category:    "Web & Content",
			GitHubURL:   "https://github.com/hegner123/shakespeare",
			Features: []string{
				"Navigate to URLs and interact with pages",
				"Take screenshots of pages or elements",
				"Execute arbitrary JavaScript in page context",
				"Inspect computed CSS styles",
				"Query elements with CSS selectors",
				"Persistent browser instance  - no startup cost per call",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Verifying UI without opening a browser",
					Problem:     "# You built a feature but need to verify it looks right.\n# Options:\n#   1. Open browser manually, navigate, inspect  - slow\n#   2. Ask the user to screenshot  - breaks flow\n#   3. Trust the code blindly  - risky\n\n# AI agents can't see browsers. They need automation.",
					ProblemLang: "bash",
					Command:     "# Navigate, screenshot, inspect  - all via MCP calls\nshakespeare navigate \"http://localhost:3000\"\nshakespeare screenshot\nshakespeare query_elements \"button.submit\"",
					Output:      "{\n  \"url\": \"http://localhost:3000\",\n  \"title\": \"My App\",\n  \"status\": 200\n}\n\n// Screenshot saved to /tmp/screenshot-1709234567.png\n\n{\n  \"elements\": [\n    {\n      \"tag\": \"button\",\n      \"text\": \"Submit\",\n      \"classes\": [\"submit\", \"btn-primary\"],\n      \"visible\": true,\n      \"bounds\": {\"x\": 120, \"y\": 450, \"width\": 80, \"height\": 36}\n    }\n  ]\n}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Browser startup", Value: "Once per session (persistent)"},
				{Label: "Screenshot latency", Value: "< 500ms"},
				{Label: "Automation scope", Value: "Navigate, click, type, screenshot, JS eval"},
			},
			InstallCmd: "npm install && npx playwright install chromium",
		},
		{
			Slug:        "notab",
			Name:        "notab",
			Tagline:     "Tab/space normalization for AI editors",
			Description: "Replaces tabs with spaces so AI agents can read and edit files. Inverse mode converts leading spaces back to tabs for Makefiles and Go files.",
			Language:    "Go",
			Category:    "File Recovery",
			GitHubURL:   "https://github.com/hegner123/notab",
			Features: []string{
				"Convert tabs to spaces (configurable width)",
				"Inverse mode: spaces back to tabs for Makefiles/Go",
				"Reports replacements and lines affected",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:   "The Problem: AI agents can't edit files with tabs",
					Problem: "# Claude Code's Edit tool uses exact string matching.\n# When a file uses tabs, the agent sees them as whitespace\n# but can't reproduce the exact tab characters in edits.\n#\n# Result: Edit fails with \"old_string not found\"\n# because the spaces in the edit don't match the tabs in the file.",
					ProblemLang: "bash",
					Command:     "notab --cli --file /path/to/problematic.go --spaces 4",
					Output:      "{\"file\":\"/path/to/problematic.go\",\"replacements\":47,\"lines_affected\":23,\"direction\":\"tabs_to_spaces\"}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Unblocks", Value: "AI agents that can't edit tabbed files"},
				{Label: "Round-trip safe", Value: "Convert to spaces, edit, convert back to tabs"},
			},
			InstallCmd: "go install github.com/hegner123/notab@latest",
		},
		{
			Slug:        "utf8",
			Name:        "utf8",
			Tagline:     "Fix malformed UTF-16/UTF-8 files",
			Description: "Corrects malformed UTF-16 and UTF-8 files into readable UTF-8. Fixes null-laced ASCII, missing BOMs, and unpaired surrogates in-place with backup.",
			Language:    "Go",
			Category:    "File Recovery",
			GitHubURL:   "https://github.com/hegner123/utf8",
			Features: []string{
				"Detect and fix UTF-16 LE/BE with or without BOM",
				"Fix null-laced ASCII (UTF-16 encoding of ASCII)",
				"Handle unpaired surrogates",
				"In-place conversion with .bak backup",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:   "The Problem: AI agents can't read UTF-16 encoded files",
					Problem: "# Some tools (looking at you, Supabase CLI) output UTF-16 files.\n# AI agents see garbled binary or empty content.\n# The Read tool returns gibberish or fails entirely.\n#\n# Manual fix: open in editor, re-save as UTF-8.\n# But AI agents can't do that.",
					ProblemLang: "bash",
					Command:     "utf8 --cli --file /path/to/database.types.ts",
					Output:      "{\"file\":\"/path/to/database.types.ts\",\"original_encoding\":\"utf16le_bom\",\"size_before\":250656,\"size_after\":125327,\"backup\":\"/path/to/database.types.ts.bak\"}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Size reduction (UTF-16 to UTF-8)", Value: "~50%"},
				{Label: "Encoding detection", Value: "UTF-16 LE/BE, BOM, null-laced ASCII"},
				{Label: "Safety", Value: "Creates .bak backup before modifying"},
			},
			InstallCmd: "go install github.com/hegner123/utf8@latest",
		},
		{
			Slug:        "cleanDiff",
			Name:        "cleanDiff",
			Tagline:     "Compact git diff as structured JSON",
			Description: "Git diff output as structured JSON with only changed lines. No context padding by default. Use for token-efficient diff review in AI workflows.",
			Language:    "Go",
			Category:    "Development",
			GitHubURL:   "https://github.com/hegner123/cleanDiff",
			Features: []string{
				"Structured JSON output with changed lines grouped by file",
				"Zero context lines by default (configurable)",
				"Stat-only mode for file-level overview",
				"Filter by specific files",
				"Support for staged changes and commit ranges",
			},
			Examples: []Example{
				{
					Title:       "The Problem: git diff is verbose and unstructured",
					Problem:     "$ git diff HEAD~1\ndiff --git a/main.go b/main.go\nindex abc1234..def5678 100644\n--- a/main.go\n+++ b/main.go\n@@ -10,7 +10,7 @@ func main() {\n     ctx := context.Background()\n     cfg := loadConfig()\n     db := connectDB(cfg)\n-    srv := newServer(db)\n+    srv := newServer(db, cfg.Logger)\n     srv.Start(ctx)\n }\n\n# 7 lines of context for 1 changed line.\n# Multiply by 20 files = massive token waste.",
					ProblemLang: "diff",
					Command:     "cleanDiff --cli --ref HEAD~1",
					Output:      "{\"summary\":{\"files_changed\":1,\"insertions\":1,\"deletions\":1},\"files\":[{\"path\":\"main.go\",\"status\":\"modified\",\"hunks\":[{\"old_start\":13,\"new_start\":13,\"lines\":[\"-    srv := newServer(db)\",\"+    srv := newServer(db, cfg.Logger)\"]}]}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Context reduction", Value: "Zero padding by default (git diff uses 3 lines)"},
				{Label: "Output format", Value: "Structured JSON vs raw unified diff"},
				{Label: "Filtering", Value: "By file path, staged only, commit range"},
			},
			InstallCmd: "go install github.com/hegner123/cleanDiff@latest",
		},
		{
			Slug:        "imports",
			Name:        "imports",
			Tagline:     "Dependency/import mapper",
			Description: "Scan directories for import statements across 11 languages. Returns per-file imports with type classification and a reverse index showing which files use each package.",
			Language:    "Go",
			Category:    "Development",
			GitHubURL:   "https://github.com/hegner123/imports",
			Features: []string{
				"Supports 11 languages: Go, Python, JS/TS, Zig, Rust, C/C++, Swift, Java/Kotlin, Ruby, Shell",
				"Import type classification: stdlib, external, local, relative, system",
				"Reverse index: package -> files that import it",
				"Auto-detects Go module from go.mod",
				"Recursive scanning with smart directory exclusions",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Understanding blast radius before refactoring",
					Problem:     "# You want to rename a package or move a module.\n# Which files import it? How many will break?\n#\n# Manual approach: grep for import statements,\n# parse different import syntaxes across languages,\n# hope you didn't miss one.",
					ProblemLang: "bash",
					Command:     "imports --cli --dir /path/to/project --recursive --ext .go",
					Output:      "{\"files\":[{\"path\":\"main.go\",\"language\":\"go\",\"imports\":[{\"package\":\"fmt\",\"type\":\"stdlib\",\"line\":3},{\"package\":\"net/http\",\"type\":\"stdlib\",\"line\":4},{\"package\":\"myapp/pkg/handlers\",\"type\":\"local\",\"line\":6}]},{\"path\":\"handlers/user.go\",\"language\":\"go\",\"imports\":[{\"package\":\"encoding/json\",\"type\":\"stdlib\",\"line\":3},{\"package\":\"myapp/pkg/models\",\"type\":\"local\",\"line\":5}]}],\"packages\":{\"fmt\":[\"main.go\"],\"net/http\":[\"main.go\"],\"myapp/pkg/handlers\":[\"main.go\"],\"encoding/json\":[\"handlers/user.go\"],\"myapp/pkg/models\":[\"handlers/user.go\"]},\"summary\":{\"files_scanned\":2,\"total_imports\":5,\"languages\":[\"go\"]}}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Languages supported", Value: "11"},
				{Label: "Import types classified", Value: "stdlib, external, local, relative, system"},
				{Label: "Reverse index", Value: "Instant lookup: package -> all importers"},
			},
			InstallCmd: "go install github.com/hegner123/imports@latest",
		},
		{
			Slug:        "conflicts",
			Name:        "conflicts",
			Tagline:     "Merge conflict parser",
			Description: "Parse files with git conflict markers into structured JSON. Returns ours/theirs content, line numbers, refs, and surrounding context. Supports standard and diff3 styles.",
			Language:    "Go",
			Category:    "Development",
			GitHubURL:   "https://github.com/hegner123/conflicts",
			Features: []string{
				"Structured JSON output with ours/theirs content",
				"Line numbers and ref labels for each side",
				"Context lines above and below conflicts",
				"Supports standard and diff3 (|||||||) styles",
				"Handles CRLF line endings",
				"Process multiple files in one call",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Parsing conflict markers from raw file content",
					Problem:     "# AI agent reads a conflicted file and sees:\n<<<<<<< HEAD\nfunc processUser(id int) error {\n=======\nfunc processUser(ctx context.Context, id int) error {\n>>>>>>> feature/add-context\n\n# The agent must manually parse these markers,\n# figure out which side is which,\n# and reason about the merge  - all from raw text.",
					ProblemLang: "go",
					Command:     "conflicts --cli --file /path/to/conflicted.go",
					Output:      "{\"files\":[{\"file\":\"/path/to/conflicted.go\",\"conflicts\":[{\"line\":10,\"end_line\":14,\"ours_ref\":\"HEAD\",\"theirs_ref\":\"feature/add-context\",\"ours\":[\"func processUser(id int) error {\"],\"theirs\":[\"func processUser(ctx context.Context, id int) error {\"],\"context_above\":[\"// processUser handles user operations\"],\"context_below\":[\"    db := getDB()\"]}]}],\"total\":1,\"has_diff3\":false,\"summary\":\"1 conflict in 1 file\"}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Conflict styles supported", Value: "Standard + diff3"},
				{Label: "Output", Value: "Structured JSON vs raw marker parsing"},
				{Label: "Multi-file", Value: "Process all conflicted files in one call"},
			},
			InstallCmd: "go install github.com/hegner123/conflicts@latest",
		},
		{
			Slug:        "sig",
			Name:        "sig",
			Tagline:     "API surface extractor",
			Description: "Extract public signatures, types, interfaces, and declarations as compact JSON  - no implementation bodies. Use instead of reading entire files when you only need the API shape.",
			Language:    "Go",
			Category:    "Development",
			GitHubURL:   "https://github.com/hegner123/sig",
			Features: []string{
				"Extracts function signatures, type/struct/interface definitions",
				"Const/var blocks included",
				"No implementation bodies  - just the API surface",
				"Supports Go (.go), TypeScript (.ts/.tsx), and C# (.cs)",
				"Optional: include private/unexported with --all",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Reading an entire file just for its API",
					Problem:     "# You need to know what functions a file exports.\n# Reading a 500-line file costs ~1,500 tokens.\n# You only needed the 10 function signatures (~100 tokens).\n#\n# 93% of tokens wasted on implementation bodies.",
					ProblemLang: "bash",
					Command:     "sig --cli /path/to/server.go",
					Output:      "{\"file\":\"server.go\",\"package\":\"main\",\"imports\":[\"context\",\"net/http\",\"log/slog\"],\"types\":[{\"name\":\"Server\",\"kind\":\"struct\",\"fields\":[{\"name\":\"addr\",\"type\":\"string\"},{\"name\":\"handler\",\"type\":\"http.Handler\"},{\"name\":\"logger\",\"type\":\"*slog.Logger\"}]}],\"functions\":[{\"name\":\"NewServer\",\"signature\":\"func NewServer(addr string, handler http.Handler, logger *slog.Logger) *Server\"},{\"name\":\"Start\",\"receiver\":\"*Server\",\"signature\":\"func (s *Server) Start(ctx context.Context) error\"},{\"name\":\"Shutdown\",\"receiver\":\"*Server\",\"signature\":\"func (s *Server) Shutdown(ctx context.Context) error\"}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Token savings vs full file read", Value: "~90%"},
				{Label: "Languages supported", Value: "Go, TypeScript, C#"},
				{Label: "Extracts", Value: "Signatures, types, interfaces, const/var"},
			},
			InstallCmd: "go install github.com/hegner123/sig@latest",
		},
		{
			Slug:        "delete",
			Name:        "delete",
			Tagline:     "Safe file removal via Trash",
			Description: "Move files and directories to macOS Trash instead of permanently deleting. Blocks system paths and handles name collisions with timestamp suffixes.",
			Language:    "Go",
			Category:    "File System",
			GitHubURL:   "https://github.com/hegner123/delete",
			Features: []string{
				"Moves to $HOME/.Trash instead of permanent deletion",
				"Blocks system paths (/System, /usr, /bin, etc.)",
				"Handles name collisions with timestamp suffix",
				"Reports original path, trash path, type, and size",
				"Works on files, directories, and symlinks",
			},
			Examples: []Example{
				{
					Title:       "The Problem: rm is permanent and dangerous for AI agents",
					Problem:     "# AI agent runs: rm -rf ./build/\n# Oops, that was the wrong directory.\n# No undo. No recovery. Data gone.\n#\n# Even worse: rm -rf with a bad variable expansion\n# could wipe important files.",
					ProblemLang: "bash",
					Command:     "delete --cli ./build/",
					Output:      "{\"original_path\":\"/Users/dev/project/build\",\"trash_path\":\"/Users/dev/.Trash/build\",\"type\":\"directory\",\"size\":15728640,\"items\":342}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Recovery", Value: "Always recoverable from Trash"},
				{Label: "Safety", Value: "Blocks system paths automatically"},
				{Label: "Replaces", Value: "rm, rmdir, rm -rf"},
			},
			InstallCmd: "go install github.com/hegner123/delete@latest",
		},
		{
			Slug:        "omni",
			Name:        "omni",
			Tagline:     "Parallel command execution",
			Description: "Run the same command across multiple arguments with flexible substitution patterns, configurable workers, and buffered output.",
			Language:    "Go",
			Category:    "Execution",
			GitHubURL:   "https://github.com/hegner123/omni",
			Features: []string{
				"Run commands across multiple targets in parallel",
				"Flexible substitution patterns",
				"Configurable worker count",
				"Buffered output to prevent interleaving",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Sequential loops are slow",
					Problem:     "# Running the same command on 10 directories sequentially:\nfor dir in pkg/*; do go test ./$dir/...; done\n\n# Each one waits for the previous to finish.\n# 10 packages x 5 seconds each = 50 seconds total.",
					ProblemLang: "bash",
					Command:     "omni --cmd \"go test ./{}\" --args \"pkg/auth,pkg/handlers,pkg/models,pkg/services\" --workers 4",
					Output:      "{\"total\":4,\"passed\":4,\"failed\":0,\"duration_ms\":8200,\"results\":[{\"arg\":\"pkg/auth\",\"exit_code\":0,\"duration_ms\":4100},{\"arg\":\"pkg/handlers\",\"exit_code\":0,\"duration_ms\":5200},{\"arg\":\"pkg/models\",\"exit_code\":0,\"duration_ms\":3800},{\"arg\":\"pkg/services\",\"exit_code\":0,\"duration_ms\":8200}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Speedup", Value: "Near-linear with worker count"},
				{Label: "Output", Value: "Buffered  - no interleaving"},
			},
			InstallCmd: "go install github.com/hegner123/omni@latest",
		},
		{
			Slug:        "hq",
			Name:        "hq",
			Tagline:     "Multi-agent coordination server",
			Description: "Coordinate multiple AI agents working on shared projects. Atomic step claiming, dependency management, heartbeat monitoring, and crash recovery via SQLite.",
			Language:    "Go",
			Category:    "Agent Coordination",
			GitHubURL:   "https://github.com/hegner123/hq",
			Features: []string{
				"Atomic step claiming  - no duplicate work",
				"Dependency management between steps",
				"Heartbeat monitoring with stale detection",
				"Crash recovery for failed steps",
				"Project/step hierarchy with status tracking",
				"SQLite-backed  - no external database needed",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Multiple AI agents stepping on each other",
					Problem:     "# You spawn 4 Claude agents to work on a project.\n# Agent 1 starts editing file A.\n# Agent 2 also starts editing file A.\n# Agent 3 depends on Agent 1's output but starts early.\n# Agent 4 crashes silently  - its work is lost.\n#\n# No coordination = wasted work, conflicts, and confusion.",
					ProblemLang: "bash",
					Command:     "# Create project with dependency-tracked steps\nhq create_project --name \"refactor-auth\" --steps '[\n  {\"name\": \"update-models\", \"deps\": []},\n  {\"name\": \"update-handlers\", \"deps\": [\"update-models\"]},\n  {\"name\": \"update-tests\", \"deps\": [\"update-handlers\"]},\n  {\"name\": \"update-docs\", \"deps\": []}\n]'",
					Output:      "{\"project_id\":\"proj_abc123\",\"name\":\"refactor-auth\",\"steps\":[{\"id\":\"step_1\",\"name\":\"update-models\",\"status\":\"pending\",\"deps\":[]},{\"id\":\"step_2\",\"name\":\"update-handlers\",\"status\":\"blocked\",\"deps\":[\"update-models\"]},{\"id\":\"step_3\",\"name\":\"update-tests\",\"status\":\"blocked\",\"deps\":[\"update-handlers\"]},{\"id\":\"step_4\",\"name\":\"update-docs\",\"status\":\"pending\",\"deps\":[]}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Concurrency", Value: "Atomic claiming prevents duplicate work"},
				{Label: "Reliability", Value: "Heartbeat monitoring + crash recovery"},
				{Label: "Dependencies", Value: "No external DB  - embedded SQLite"},
			},
			InstallCmd: "go install github.com/hegner123/hq@latest",
		},
		{
			Slug:        "devops",
			Name:        "devops",
			Tagline:     "Remote server management via SSH",
			Description: "Manage remote applications via SSH. Single codebase, two binaries. Persistent SSH connections, SQLite metadata, command audit logging. Deploy, restart, check health, tail logs.",
			Language:    "Go",
			Category:    "DevOps",
			GitHubURL:   "https://github.com/hegner123/devops",
			Features: []string{
				"Single codebase -> local MCP tool + remote agent (build tags)",
				"Persistent SSH connections",
				"SQLite metadata and command audit logging",
				"Deploy, restart, stop, health check, log tailing",
				"Content filtering for log output",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Managing remote servers from an AI agent",
					Problem:     "# AI agents need to deploy code, check health, tail logs.\n# Raw SSH commands are error-prone and stateless.\n# No audit trail. No persistent connections.\n# Every command re-authenticates.",
					ProblemLang: "bash",
					Command:     "devops status --server production",
					Output:      "{\"server\":\"production\",\"host\":\"10.0.1.5\",\"apps\":[{\"name\":\"api\",\"status\":\"running\",\"pid\":12345,\"uptime\":\"3d 14h\",\"port\":8080,\"health\":\"ok\"},{\"name\":\"worker\",\"status\":\"running\",\"pid\":12346,\"uptime\":\"3d 14h\",\"health\":\"ok\"}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Architecture", Value: "Single codebase, two binaries"},
				{Label: "Connection", Value: "Persistent SSH (no re-auth per command)"},
				{Label: "Audit", Value: "Full command logging in SQLite"},
			},
			InstallCmd: "go install github.com/hegner123/devops@latest",
		},
		{
			Slug:        "mem",
			Name:        "mem",
			Tagline:     "Persistent memory for AI agents",
			Description: "Key-value storage with tagging and full-text search, backed by SQLite. Let AI agents store and recall facts across sessions.",
			Language:    "Go",
			Category:    "RAG & Memory",
			GitHubURL:   "https://github.com/hegner123/mem",
			Features: []string{
				"Key-value storage with tagging",
				"Full-text search across stored memories",
				"SQLite-backed  - no external dependencies",
				"Store, recall, list, and forget operations",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:       "The Problem: AI agents forget everything between sessions",
					Problem:     "# Session 1: \"The database is on port 5431, not 5432\"\n# Session 2: \"What port is the database on?\"\n# Agent: \"Typically 5432\"  - WRONG\n#\n# Context windows reset. Conversation history is gone.\n# Important facts must be rediscovered every time.",
					ProblemLang: "bash",
					Command:     "mem store --key \"db-port\" --value \"PostgreSQL runs on port 5431 (non-standard)\" --tags \"database,config\"",
					Output:      "{\"stored\":true,\"key\":\"db-port\",\"tags\":[\"database\",\"config\"]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Storage", Value: "SQLite  - zero setup"},
				{Label: "Retrieval", Value: "Key lookup + full-text search + tag filtering"},
				{Label: "Persistence", Value: "Survives across all sessions"},
			},
			InstallCmd: "go install github.com/hegner123/mem@latest",
		},
		{
			Slug:        "ingest",
			Name:        "ingest",
			Tagline:     "RAG document ingestion pipeline",
			Description: "Process markdown into semantic vector embeddings stored in PostgreSQL+pgvector. Add, list, delete, and search documents for retrieval-augmented generation.",
			Language:    "Go",
			Category:    "RAG & Memory",
			GitHubURL:   "https://github.com/hegner123/ingest",
			Features: []string{
				"Ingest markdown files into vector embeddings",
				"PostgreSQL + pgvector storage",
				"Ollama embedding via nomic-embed-text",
				"Add, list, delete, and search operations",
				"Language filtering for search results",
			},
			Examples: []Example{
				{
					Title:       "The Problem: AI agents can't search your documentation by meaning",
					Problem:     "# You have 200 markdown docs across your project.\n# Grep finds exact strings, not concepts.\n# \"How do I handle authentication?\" returns nothing\n# because no file contains that exact phrase.",
					ProblemLang: "bash",
					Command:     "ingest add --path ./docs --language go --recursive",
					Output:      "{\"ingested\":15,\"skipped\":2,\"errors\":0,\"language\":\"go\",\"path\":\"./docs\"}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Search type", Value: "Semantic (meaning-based, not keyword)"},
				{Label: "Embedding model", Value: "nomic-embed-text via Ollama (768 dims)"},
				{Label: "Storage", Value: "PostgreSQL + pgvector"},
			},
			InstallCmd: "go install github.com/hegner123/ingest@latest",
		},
		{
			Slug:        "reporter",
			Name:        "reporter",
			Tagline:     "Structured Go test failure reports",
			Description: "Parse go test output into structured failure reports. Auto-detects JSON or verbose format. Extracts test name, package, source location, and diagnostic output. Filters parent test noise.",
			Language:    "Go",
			Category:    "DevOps",
			GitHubURL:   "https://github.com/hegner123/reporter",
			Features: []string{
				"Parses go test -json and go test -v output",
				"Extracts test name, package, source location",
				"Filters parent test noise  - reports only leaf failures",
				"Structured JSON output",
			},
			Examples: []Example{
				{
					Title:       "The Problem: go test output is verbose and hard to parse",
					Problem:     "$ go test -v ./...\n--- FAIL: TestUserCreate (0.02s)\n    --- FAIL: TestUserCreate/invalid_email (0.01s)\n        user_test.go:45: expected error for invalid email\n            got: nil\n            want: ErrInvalidEmail\n--- FAIL: TestUserCreate/duplicate (0.01s)\n    user_test.go:67: unexpected error\n        got: context deadline exceeded\n        want: ErrDuplicate\nFAIL\n\n# Parent test (TestUserCreate) clutters the output.\n# Source locations mixed with diagnostic text.\n# AI agents waste tokens parsing this manually.",
					ProblemLang: "bash",
					Command:     "go test -v ./... | reporter --cli",
					Output:      "{\"failures\":[{\"test\":\"TestUserCreate/invalid_email\",\"package\":\"myapp/pkg/users\",\"file\":\"user_test.go\",\"line\":45,\"message\":\"expected error for invalid email\\ngot: nil\\nwant: ErrInvalidEmail\"},{\"test\":\"TestUserCreate/duplicate\",\"package\":\"myapp/pkg/users\",\"file\":\"user_test.go\",\"line\":67,\"message\":\"unexpected error\\ngot: context deadline exceeded\\nwant: ErrDuplicate\"}],\"total_tests\":12,\"passed\":10,\"failed\":2}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Noise reduction", Value: "Filters parent tests, keeps only leaf failures"},
				{Label: "Formats", Value: "go test -json and go test -v"},
				{Label: "Output", Value: "Structured JSON with file + line numbers"},
			},
			InstallCmd: "go install github.com/hegner123/reporter@latest",
		},
		{
			Slug:        "init",
			Name:        "init",
			Tagline:     "Lightweight project bootstrapper",
			Description: "Embed and write template files (LICENSE, CONTRIBUTING.md) at compile time. Refuses to overwrite existing files. Fast project scaffolding for new tools.",
			Language:    "Go",
			Category:    "Execution",
			GitHubURL:   "https://github.com/hegner123/init",
			Features: []string{
				"Embeds templates at compile time",
				"Writes LICENSE, CONTRIBUTING.md, and scaffolding",
				"Refuses to overwrite existing files",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Repeating boilerplate for every new project",
					Problem:     "# Every new tool needs:\n# - LICENSE file\n# - CONTRIBUTING.md\n# - .gitignore\n# - Basic project structure\n#\n# Copy-paste from last project, update names,\n# forget something, fix it later.",
					ProblemLang: "bash",
					Command:     "init --cli --name my-new-tool --license MIT",
					Output:      "{\"created\":[\"LICENSE\",\"CONTRIBUTING.md\",\".gitignore\"],\"skipped\":[],\"name\":\"my-new-tool\"}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Templates", Value: "Embedded at compile time  - no external files"},
				{Label: "Safety", Value: "Never overwrites existing files"},
			},
			InstallCmd: "go install github.com/hegner123/init@latest",
		},
		{
			Slug:        "split",
			Name:        "split",
			Tagline:     "File splitting for large files",
			Description: "Split large files into manageable chunks for AI processing. Respects code boundaries and produces structured output.",
			Language:    "Go",
			Category:    "File System",
			GitHubURL:   "https://github.com/hegner123/split",
			Features: []string{
				"Split files by line count or byte size",
				"Respects code boundaries (functions, blocks)",
				"Structured JSON output with chunk metadata",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Files too large for AI context windows",
					Problem:     "# A 3000-line file exceeds what an AI can process at once.\n# Manually splitting risks breaking mid-function.\n# You need smart boundaries, not arbitrary line cuts.",
					ProblemLang: "bash",
					Command:     "split --cli --file large_module.go --lines 500",
					Output:      "{\"file\":\"large_module.go\",\"total_lines\":2847,\"chunks\":6,\"parts\":[{\"start\":1,\"end\":498,\"lines\":498},{\"start\":499,\"end\":997,\"lines\":499},{\"start\":998,\"end\":1495,\"lines\":498},{\"start\":1496,\"end\":1993,\"lines\":498},{\"start\":1994,\"end\":2491,\"lines\":498},{\"start\":2492,\"end\":2847,\"lines\":356}]}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Boundary awareness", Value: "Respects code blocks"},
				{Label: "Split modes", Value: "By lines or bytes"},
			},
			InstallCmd: "go install github.com/hegner123/split@latest",
		},
		{
			Slug:        "splice",
			Name:        "splice",
			Tagline:     "Targeted file section replacement",
			Description: "Replace specific line ranges in files. Insert, replace, or delete sections by line number. Safer than full-file rewrites for targeted edits.",
			Language:    "Go",
			Category:    "File System",
			GitHubURL:   "https://github.com/hegner123/splice",
			Features: []string{
				"Replace, insert, or delete by line range",
				"Safer than full-file rewrites",
				"Dry-run mode for preview",
				"Structured JSON output with change summary",
				"MCP server and CLI modes",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Editing specific sections of large files",
					Problem:     "# You need to replace lines 45-60 in a 2000-line file.\n# The Edit tool requires matching the exact string content.\n# If the content has changed, the edit fails.\n# Reading the whole file to find context wastes tokens.",
					ProblemLang: "bash",
					Command:     "splice --cli --file config.go --start 45 --end 60 --content 'newConfigBlock'",
					Output:      "{\"file\":\"config.go\",\"action\":\"replace\",\"start\":45,\"end\":60,\"lines_removed\":16,\"lines_inserted\":1,\"new_total\":1985}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Precision", Value: "Line-range targeting vs full-file rewrite"},
				{Label: "Safety", Value: "Dry-run preview available"},
			},
			InstallCmd: "go install github.com/hegner123/splice@latest",
		},
		{
			Slug:        "tabcount",
			Name:        "tabcount",
			Tagline:     "Count tabs in files",
			Description: "Count tab characters in files and directories. Quick diagnostic for tab/space consistency issues before editing.",
			Language:    "Go",
			Category:    "File Recovery",
			GitHubURL:   "https://github.com/hegner123/tabcount",
			Features: []string{
				"Count tabs in single files or entire directories",
				"Report per-file tab counts",
				"Quick diagnostic before using notab",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Is this file using tabs or spaces?",
					Problem:     "# Before editing, you need to know if a file has tabs.\n# cat -A shows every character  - too verbose.\n# You just need a count.",
					ProblemLang: "bash",
					Command:     "tabcount --cli --dir ./src --ext .go",
					Output:      "{\"files\":[{\"path\":\"src/main.go\",\"tabs\":142},{\"path\":\"src/server.go\",\"tabs\":98},{\"path\":\"src/config.go\",\"tabs\":0}],\"total_tabs\":240,\"files_with_tabs\":2,\"files_without_tabs\":1}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Diagnostic for", Value: "notab (convert tabs before editing)"},
				{Label: "Scope", Value: "Single file or directory scan"},
			},
			InstallCmd: "go install github.com/hegner123/tabcount@latest",
		},
		{
			Slug:        "errs",
			Name:        "errs",
			Tagline:     "Error analysis for Go projects",
			Description: "Analyze error handling patterns in Go code. Find unchecked errors, missing wraps, and error handling anti-patterns.",
			Language:    "Go",
			Category:    "Development",
			GitHubURL:   "https://github.com/hegner123/errs",
			Features: []string{
				"Find unchecked errors in Go code",
				"Detect missing error wrapping",
				"Identify error handling anti-patterns",
				"Structured JSON output",
			},
			Examples: []Example{
				{
					Title:       "The Problem: Hidden error handling bugs",
					Problem:     "# Go requires explicit error handling, but mistakes slip through:\n# - Errors assigned to _ silently\n# - Missing error wrapping loses context\n# - err == nil checks that should use errors.Is()\n#\n# Linters catch some, but not domain-specific patterns.",
					ProblemLang: "bash",
					Command:     "errs --cli --dir ./pkg --ext .go",
					Output:      "{\"issues\":[{\"file\":\"handler.go\",\"line\":34,\"type\":\"unchecked_error\",\"message\":\"error from db.Close() assigned to _\"},{\"file\":\"service.go\",\"line\":78,\"type\":\"unwrapped_error\",\"message\":\"error returned without context wrapping\"}],\"total\":2,\"by_type\":{\"unchecked_error\":1,\"unwrapped_error\":1}}",
					OutputLang:  "json",
				},
			},
			Stats: []Stat{
				{Label: "Checks", Value: "Unchecked errors, missing wraps, anti-patterns"},
				{Label: "Language", Value: "Go-specific analysis"},
			},
			InstallCmd: "go install github.com/hegner123/errs@latest",
		},
	}
}

func ToolBySlug(slug string) (Tool, bool) {
	for _, t := range AllTools() {
		if t.Slug == slug {
			return t, true
		}
	}
	return Tool{}, false
}

func ToolsByCategory() map[string][]Tool {
	cats := make(map[string][]Tool)
	for _, t := range AllTools() {
		cats[t.Category] = append(cats[t.Category], t)
	}
	return cats
}

func CategoryOrder() []string {
	return []string{
		"Search & Replace",
		"Web & Content",
		"File System",
		"File Recovery",
		"Development",
		"RAG & Memory",
		"Agent Coordination",
		"Execution",
		"DevOps",
	}
}
