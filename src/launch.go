package main

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

var plain = regexp.MustCompile(`^[A-Za-z0-9_./:=@%+-]+$`)

func quote(text string) string {
	if plain.MatchString(text) {
		return text
	}
	return "'" + strings.ReplaceAll(text, "'", `'\''`) + "'"
}

// split takes a text apart like a shell, but fills nothing in.
func split(text string) []string {
	parts := []string{}
	var part strings.Builder
	inPart, quoted := false, rune(0)
	letters := []rune(text)
	for index := 0; index < len(letters); index++ {
		letter := letters[index]
		hasNext := index+1 < len(letters)
		switch {
		case quoted != 0 && letter == quoted:
			quoted = 0
		case letter == '\\' && hasNext && (quoted == 0 || quoted == '"' && strings.ContainsRune(`"\`, letters[index+1])):
			index++
			part.WriteRune(letters[index])
			inPart = true
		case quoted != 0:
			part.WriteRune(letter)
		case letter == '"' || letter == '\'':
			quoted, inPart = letter, true
		case letter == ' ' || letter == '\t' || letter == '\n':
			if inPart {
				parts = append(parts, part.String())
				part.Reset()
				inPart = false
			}
		default:
			part.WriteRune(letter)
			inPart = true
		}
	}
	if inPart {
		parts = append(parts, part.String())
	}
	return parts
}

// findDelve is the path of the debugger, or an empty text.
func findDelve() string {
	home, _ := os.UserHomeDir()
	places := []string{filepath.Join(data, "delve", "dlv")}
	for _, folder := range filepath.SplitList(os.Getenv("PATH")) {
		places = append(places, filepath.Join(folder, "dlv"))
	}
	for _, folder := range filepath.SplitList(os.Getenv("GOPATH")) {
		places = append(places, filepath.Join(folder, "bin", "dlv"))
	}
	places = append(places, filepath.Join(home, "go", "bin", "dlv"))
	for _, place := range places {
		if info, err := os.Stat(place); err == nil && !info.IsDir() && info.Mode()&0o111 != 0 {
			return place
		}
	}
	return ""
}

// launch writes the steps as a script for run.sh. The program then takes the place of the script, so that it gets
// Ctrl+C itself, and can end in good order.
func launch(configs *Configs, config *Config, isDebug bool) (string, error) {
	settings := configs.settings
	own := settings.fields(config.id())
	arguments, flags := config.arguments, config.flags
	if own["arguments"] != nil {
		arguments = *own["arguments"]
	}
	if own["flags"] != nil {
		flags = *own["flags"]
	}
	version, wanted := configs.version(config)
	if version == nil {
		return "", fmt.Errorf("this project needs Go %s. Download it in the Go tab", wanted)
	}
	delve := findDelve()
	if isDebug && delve == "" {
		return "", errors.New(`Delve, the debugger for Go, is not on this Mac. Click "Install Delve" in the Go tab`)
	}
	if config.kind == application && configs.get(config.id()) != nil && settings.Last != config.id() {
		settings.Last = config.id()
		if err := settings.save(); err != nil {
			return "", err
		}
	}

	var script strings.Builder
	line := func(words ...string) {
		quoted := make([]string, len(words))
		for index, word := range words {
			quoted[index] = quote(word)
		}
		script.WriteString(strings.Join(quoted, " ") + "\n")
	}
	line("set", "-e")
	line("started", config.id(), config.name)
	line("unset", "GOROOT")
	script.WriteString("export PATH=" + quote(filepath.Join(version.folder, "bin")) + `:"$PATH"` + "\n")
	for _, env := range config.environment {
		if env.name != "GOROOT" && env.name != "PATH" {
			line("export", env.name+"="+env.value)
		}
	}
	line("cd", config.folder)
	line("echo", config.name+" · Go "+version.version)
	if count := len(config.environment); count > 0 {
		line("echo", fmt.Sprintf("Variables from GoLand: %d", count))
	}
	program := filepath.Join(version.folder, "bin", "go")
	target := []string{"."}
	if config.all {
		target = []string{"./..."}
	}
	if len(config.files) > 0 {
		target = config.files
	}
	breakpoints := ""
	if isDebug {
		file, err := writeBreakpoints(settings, configs.project.top)
		if err != nil {
			return "", err
		}
		breakpoints = file
		line("echo", "Useful: break FILE:LINE, continue, next, step, locals, print NAME, stack, exit")
	}

	if config.kind == test {
		if isDebug {
			if config.all {
				return "", errors.New("only the tests of one package can be debugged. Right-click a test file instead")
			}
			command := []string{"exec", delve, "test", "--check-go-version=false", "--init=" + breakpoints}
			if flags != "" {
				command = append(command, "--build-flags="+flags)
			}
			command = append(command, "--")
			if config.pattern != "" {
				command = append(command, "-test.run="+config.pattern)
			}
			line(append(command, "-test.v")...)
			return script.String(), nil
		}
		command := append([]string{"exec", program, "test", "-v"}, split(flags)...)
		if config.pattern != "" {
			command = append(command, "-run="+config.pattern)
		}
		command = append(command, target...)
		if arguments != "" {
			command = append(append(command, "-args"), split(arguments)...)
		}
		line(command...)
		return script.String(), nil
	}

	// Built and then started, as "go run" would stand between the terminal and the program.
	binary := filepath.Join(data, "bin", hash(configs.project.top+config.id()), binaryName(config))
	if err := os.MkdirAll(filepath.Dir(binary), 0o700); err != nil {
		return "", err
	}
	command := append([]string{program, "build"}, split(flags)...)
	if isDebug {
		command = append(command, "-gcflags=all=-N -l")
	}
	line(append(append(command, "-o", binary), target...)...)
	line("cd", config.working)
	if isDebug {
		line(append([]string{"exec", delve, "exec", "--check-go-version=false", "--init=" + breakpoints, binary, "--"}, split(arguments)...)...)
	} else {
		line(append([]string{"exec", binary}, split(arguments)...)...)
	}
	return script.String(), nil
}

// binaryName is what the program is called in the list of running ones.
func binaryName(config *Config) string {
	name := strings.TrimSuffix(filepath.Base(config.folder), ".go")
	if len(config.files) == 1 {
		name = strings.TrimSuffix(filepath.Base(config.files[0]), ".go")
	}
	return name
}
