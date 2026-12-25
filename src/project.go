package main

import (
	"go/ast"
	"go/build"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const maxDepth = 8

var skipped = map[string]bool{"vendor": true, "node_modules": true, "testdata": true}

// Module is a folder with a go.mod.
type Module struct{ folder, path string }

// Project is what is in a repository, as its files tell. Go is not asked: that takes seconds.
type Project struct {
	top string
	// work is the go.work at the top, if there is one.
	work    string
	modules []*Module
	// mains are the folders with a package main that can be built.
	mains []string
}

var moduleLine = regexp.MustCompile(`(?m)^module\s+"?([^\s"]+)`)

func readProject(top string) *Project {
	project := &Project{top: top}
	if _, err := os.Stat(filepath.Join(top, "go.work")); err == nil {
		project.work = filepath.Join(top, "go.work")
	}
	folders := []string{}
	_ = filepath.WalkDir(top, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			// A folder that cannot be read has nothing to start.
			if entry != nil && entry.IsDir() {
				return filepath.SkipDir
			}
			return nil
		}
		name := entry.Name()
		if entry.IsDir() {
			relative, _ := filepath.Rel(top, path)
			tooDeep := strings.Count(relative, string(filepath.Separator)) >= maxDepth
			if path != top && (strings.HasPrefix(name, ".") || strings.HasPrefix(name, "_") || skipped[name] || tooDeep) {
				return filepath.SkipDir
			}
			folders = append(folders, path)
		} else if name == "go.mod" {
			if text, err := os.ReadFile(path); err == nil {
				if found := moduleLine.FindSubmatch(text); found != nil {
					project.modules = append(project.modules, &Module{filepath.Dir(path), string(found[1])})
				}
			}
		}
		return nil
	})
	for _, folder := range folders {
		if hasMain(folder) {
			project.mains = append(project.mains, folder)
		}
	}
	return project
}

// hasMain tells whether the files that count on this Mac are a package main with a func main.
func hasMain(folder string) bool {
	found, err := build.Default.ImportDir(folder, 0)
	if found == nil || found.Name != "main" {
		return false
	}
	// Mistakes in the code are told when it is started.
	_ = err
	for _, name := range append(append([]string{}, found.GoFiles...), found.CgoFiles...) {
		if fileHasMain(filepath.Join(folder, name)) {
			return true
		}
	}
	return false
}

func fileHasMain(path string) bool {
	file, _ := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if file == nil || file.Name == nil || file.Name.Name != "main" {
		return false
	}
	for _, declaration := range file.Decls {
		if function, is := declaration.(*ast.FuncDecl); is && function.Recv == nil && function.Name.Name == "main" {
			return true
		}
	}
	return false
}

// moduleOf is the module that a folder is in, or nil.
func (project *Project) moduleOf(folder string) *Module {
	var found *Module
	for _, module := range project.modules {
		if isIn(folder, module.folder) && (found == nil || len(module.folder) > len(found.folder)) {
			found = module
		}
	}
	return found
}

func isIn(path, folder string) bool {
	return path == folder || strings.HasPrefix(path, folder+string(filepath.Separator))
}

// folderOf is where a package of this project is, or an empty text.
func (project *Project) folderOf(importPath string) string {
	modules := append([]*Module{}, project.modules...)
	sort.Slice(modules, func(a, b int) bool { return len(modules[a].path) > len(modules[b].path) })
	for _, module := range modules {
		if importPath == module.path || strings.HasPrefix(importPath, module.path+"/") {
			folder := filepath.Join(module.folder, filepath.FromSlash(strings.TrimPrefix(importPath, module.path)))
			if info, err := os.Stat(folder); err == nil && info.IsDir() {
				return folder
			}
		}
	}
	return ""
}

// uses tells whether a package needs another one, also by way of a third.
func (project *Project) uses(folder, other string, seen map[string]bool) bool {
	if folder == other {
		return true
	}
	if seen[folder] {
		return false
	}
	seen[folder] = true
	found, _ := build.Default.ImportDir(folder, 0)
	if found == nil {
		return false
	}
	for _, name := range found.Imports {
		if next := project.folderOf(name); next != "" && project.uses(next, other, seen) {
			return true
		}
	}
	return false
}
