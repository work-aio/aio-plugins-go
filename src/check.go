package main

import (
	"errors"
	"fmt"
	"go/parser"
	"go/scanner"
	"go/token"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
)

var found = regexp.MustCompile(`^(?:vet: )?(\S.*?\.go):(\d+):(?:(\d+):)? (.+)$`)

// check prints what is wrong with a file and its package, as path:line:column: message.
func check(configs *Configs, path string) error {
	path, err := filepath.EvalSymlinks(path)
	if err != nil {
		return err
	}
	_, err = parser.ParseFile(token.NewFileSet(), path, nil, parser.AllErrors|parser.SkipObjectResolution)
	var list scanner.ErrorList
	if errors.As(err, &list) {
		for _, item := range list {
			fmt.Printf("%s:%d:%d: %s\n", path, item.Pos.Line, max(1, item.Pos.Column), item.Msg)
		}
		return nil
	}
	if err != nil {
		return err
	}

	// The syntax is right, so Go can look at the types and at what is likely wrong.
	folder := filepath.Dir(path)
	version, wanted := configs.version(&Config{folder: folder})
	if version == nil {
		return fmt.Errorf("this project needs Go %s. Download it in the Go tab", wanted)
	}
	output, err := ask(version, folder, "vet", ".")
	if err == nil {
		return nil
	}
	if strings.Contains(output, "vet: ") {
		// Of what the compiler finds, vet only tells the first.
		more, _ := ask(version, folder, "build", "-gcflags=-e", "-o", os.DevNull, ".")
		output += "\n" + more
	}
	any, seen := false, map[string]bool{}
	for _, line := range strings.Split(output, "\n") {
		parts := found.FindStringSubmatch(strings.TrimSpace(line))
		if parts == nil {
			continue
		}
		any = true
		place := parts[1]
		if !filepath.IsAbs(place) {
			place = filepath.Join(folder, place)
		}
		if parts[3] == "" {
			parts[3] = "1"
		}
		problem := fmt.Sprintf("%s:%s:%s: %s", filepath.Clean(place), parts[2], parts[3], parts[4])
		if !seen[problem] {
			fmt.Println(problem)
		}
		seen[problem] = true
	}
	if !any {
		// Such as a file that is not built on this Mac, or a library that cannot be downloaded.
		return errors.New(strings.TrimSpace(output))
	}
	return nil
}

// ask runs Go in a folder and gives all that it prints.
func ask(version *Version, folder string, arguments ...string) (string, error) {
	command := exec.Command(filepath.Join(version.folder, "bin", "go"), arguments...)
	command.Dir = folder
	for _, variable := range os.Environ() {
		if !strings.HasPrefix(variable, "GOROOT=") {
			command.Env = append(command.Env, variable)
		}
	}
	output, err := command.CombinedOutput()
	return string(output), err
}
