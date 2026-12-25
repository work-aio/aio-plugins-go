package main

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"strings"
)

// toggleBreakpoint sets a breakpoint, or removes it when it is there. When there is nothing to stop at in the line,
// it is the next one where there is.
func toggleBreakpoint(settings *Settings, top, path string, line int) error {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	files := token.NewFileSet()
	file, err := parser.ParseFile(files, path, nil, parser.SkipObjectResolution)
	if file == nil {
		return err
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
		return fmt.Errorf("there is nothing to stop at in line %d or after it", line)
	}
	relative, err := filepath.Rel(top, path)
	if err != nil {
		return err
	}
	place := fmt.Sprintf("%s:%d", relative, best)
	kept := without(settings.Breakpoints, place)
	if len(kept) < len(settings.Breakpoints) {
		fmt.Println("Breakpoint removed: " + place)
	} else {
		kept = append(kept, place)
		fmt.Println("Breakpoint set: " + place)
	}
	fmt.Println("It counts from the next time that the debugger is started.")
	settings.Breakpoints = kept
	return settings.save()
}

// writeBreakpoints writes the commands that Delve starts with.
func writeBreakpoints(settings *Settings, top string) (string, error) {
	var commands strings.Builder
	for _, place := range settings.Breakpoints {
		// Delve takes a space for the end, and finds a file by the last part of its path.
		path := filepath.Join(top, place)
		if index := strings.LastIndex(path, " "); index >= 0 {
			path = path[index:]
			path = path[strings.Index(path, "/")+1:]
		}
		commands.WriteString("break " + path + "\n")
	}
	if len(settings.Breakpoints) > 0 {
		commands.WriteString("continue\n")
	}
	file := strings.TrimSuffix(settings.file, ".json") + ".dlv"
	if err := os.MkdirAll(filepath.Dir(file), 0o700); err != nil {
		return "", err
	}
	return file, os.WriteFile(file, []byte(commands.String()), 0o600)
}
