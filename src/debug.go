package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

// Breakpoint is a line that the user marked in the editor. The app keeps them, and names the file in AIO_BREAKPOINTS.
type Breakpoint struct {
	path string
	line int
}

func breakpoints() []Breakpoint {
	found := []Breakpoint{}
	text, err := os.ReadFile(os.Getenv("AIO_BREAKPOINTS"))
	if err != nil {
		// There are none.
		return found
	}
	for _, row := range strings.Split(string(text), "\n") {
		number, path, _ := strings.Cut(row, "\t")
		line, err := strconv.Atoi(number)
		if err == nil && strings.HasSuffix(path, ".go") {
			found = append(found, Breakpoint{path, line})
		}
	}
	return found
}

// shownBreakpoints is for the panel, such as shop.go:12.
func shownBreakpoints() []string {
	shown := []string{}
	for _, item := range breakpoints() {
		shown = append(shown, fmt.Sprintf("%s:%d", filepath.Base(item.path), item.line))
	}
	return shown
}

// stopAt is the line itself, or the next one where there is something to stop at.
func stopAt(path string, line int) (int, error) {
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
	if file == nil {
		return 0, err
	}
	best := 0
	ast.Inspect(file, func(node ast.Node) bool {
		statement, is := node.(ast.Stmt)
		if !is {
			return true
		}
		switch node.(type) {
		case *ast.BlockStmt, *ast.EmptyStmt, *ast.LabeledStmt, *ast.CaseClause, *ast.CommClause:
			return true
		}
		// "//line" comments of generated code do not count here.
		if at := files.PositionFor(statement.Pos(), false).Line; at >= line && (best == 0 || at < best) {
			best = at
		}
		return true
	})
	if best == 0 {
		return 0, fmt.Errorf("there is nothing to stop at in line %d of %s or after it", line, filepath.Base(path))
	}
	return best, nil
}

// writeBreakpoints writes the commands that Delve starts with.
func writeBreakpoints(settings *Settings) (string, error) {
	var commands strings.Builder
	seen := map[string]bool{}
	for _, item := range breakpoints() {
		line, err := stopAt(item.path, item.line)
		if err != nil {
			fmt.Fprintln(os.Stderr, err)
			continue
		}
		path := fmt.Sprintf("%s:%d", item.path, line)
		if seen[path] {
			continue
		}
		seen[path] = true
		// Delve takes a space for the end, and finds a file by the last part of its path.
		if index := strings.LastIndex(path, " "); index >= 0 {
			path = path[index:]
			path = path[strings.Index(path, "/")+1:]
		}
		commands.WriteString("break " + path + "\n")
	}
	if len(seen) > 0 {
		commands.WriteString("continue\n")
	}
	file := strings.TrimSuffix(settings.file, ".json") + ".dlv"
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return "", err
	}
	return file, os.WriteFile(file, []byte(commands.String()), 0o600)
}
