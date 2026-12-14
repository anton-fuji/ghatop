package review

import (
	"regexp"
	"strings"
)

// Both the error navigator and gf use the same set of source locations.
// Prefer structured diagnostics over unrelated paths quoted in their text.
const sourceFile = `(?:^|[ (\t])(?:##\[error\])?([^():\s]+\.[a-zA-Z0-9_]+)`

var (
	githubPos = regexp.MustCompile(`(?:^|[ ,])file=([^,]+),(?:[^,:]*,)*line=([0-9]+)(?:$|[:, ])`)
	pythonPos = regexp.MustCompile(`File "([^"]+)", line ([0-9]+)`)
	// TypeScript and C# use file(line,column), Kotlin file: (line, column).
	compilerPos = regexp.MustCompile(sourceFile + `(?::\s*)?\(([0-9]+)(?:,\s*[0-9]+){0,3}\)(?:$|[: \t])`)
	// Go, Rust, GCC, Node and Java stacks, .NET stacks and Maven diagnostics.
	sourcePos = regexp.MustCompile(sourceFile + `:(?:line )?([0-9]+)(?::[0-9]+)?(?:$|[: )\t])`)
	mavenPos  = regexp.MustCompile(sourceFile + `:\[([0-9]+),\s*[0-9]+\]`)
)

// JobLogLocation returns a diagnostic file and line, or an empty string.
func JobLogLocation(line string) string {
	var m []string
	if strings.Contains(line, "file=") {
		m = githubPos.FindStringSubmatch(line)
	}
	if m == nil && strings.Contains(line, `File "`) {
		m = pythonPos.FindStringSubmatch(line)
	}
	if m == nil && strings.Contains(line, ":[") {
		m = mavenPos.FindStringSubmatch(line)
	}
	if m == nil && strings.Contains(line, "(") {
		m = compilerPos.FindStringSubmatch(line)
	}
	if m == nil && strings.Contains(line, ":") {
		m = sourcePos.FindStringSubmatch(line)
	}
	if m == nil {
		return ""
	}
	return m[1] + ":" + m[2]
}
