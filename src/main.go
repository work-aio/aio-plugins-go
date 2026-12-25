// The part of the plugin that has to understand Go. Started by scripts/go.sh in the folder of the project,
// with what to do as the first argument. Only the standard library is used, so that nothing has to be downloaded.
package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(arguments []string) error {
	if len(arguments) == 0 {
		return errors.New("there is nothing to do")
	}
	top, err := os.Getwd()
	if err != nil {
		return err
	}
	if top, err = filepath.EvalSymlinks(top); err != nil {
		return err
	}
	settings, err := readSettings(top)
	if err != nil {
		return err
	}
	switch arguments[0] {
	case "find":
		found, err := describe(newConfigs(top, settings))
		if err != nil {
			return err
		}
		return json.NewEncoder(os.Stdout).Encode(found)
	case "plan":
		return plan(newConfigs(top, settings), arguments[1:])
	case "choose":
		return choose(settings)
	case "breakpoint":
		line, err := strconv.Atoi(arguments[2])
		if err != nil {
			return err
		}
		return toggleBreakpoint(settings, top, arguments[1], line)
	case "unbreak":
		place, err := io.ReadAll(os.Stdin)
		if err != nil {
			return err
		}
		settings.Breakpoints = without(settings.Breakpoints, strings.TrimSpace(string(place)))
		return settings.save()
	case "check":
		return check(newConfigs(top, settings), arguments[1])
	}
	return fmt.Errorf("there is nothing called %s", arguments[0])
}

// plan writes the steps for run.sh: FILE run|debug ID, or FILE run|debug file PATH.
func plan(configs *Configs, arguments []string) error {
	out, isDebug, which := arguments[0], arguments[1] == "debug", arguments[2]
	var config *Config
	if which == "file" {
		path, err := filepath.EvalSymlinks(arguments[3])
		if err != nil {
			return err
		}
		if config, err = configs.forFile(path); err != nil {
			return err
		}
	} else if which == "" {
		if config = configs.smart(); config == nil {
			return errors.New("nothing was found that can be started: no package main in this project")
		}
	} else if config = configs.get(which); config == nil {
		return errors.New("this way to start is not there any more")
	}
	script, err := launch(configs, config, isDebug)
	if err != nil {
		return err
	}
	return os.WriteFile(out, []byte(script), 0o600)
}

func choose(settings *Settings) error {
	var chosen struct {
		Go     *string            `json:"go"`
		Config string             `json:"config"`
		Fields map[string]*string `json:"fields"`
	}
	if err := json.NewDecoder(os.Stdin).Decode(&chosen); err != nil {
		return err
	}
	if chosen.Go != nil {
		settings.Go = *chosen.Go
	}
	for field, value := range chosen.Fields {
		settings.setField(chosen.Config, field, value)
	}
	return settings.save()
}

// describe is what the panel shows. Arguments and variables of GoLand stay here: there can be passwords in them.
func describe(configs *Configs) (map[string]any, error) {
	settings := configs.settings
	list := []map[string]any{}
	for _, config := range configs.all {
		hidden := []string{}
		if config.arguments != "" {
			hidden = append(hidden, "arguments")
		}
		if config.flags != "" {
			hidden = append(hidden, "flags")
		}
		if count := len(config.environment); count == 1 {
			hidden = append(hidden, "1 variable")
		} else if count > 1 {
			hidden = append(hidden, fmt.Sprintf("%d variables", count))
		}
		list = append(list, map[string]any{
			"id": config.id(), "name": config.name, "type": config.kind, "goland": config.fromGoLand,
			"place": config.place(configs.project.top), "hidden": hidden, "own": settings.fields(config.id()),
		})
	}
	smart := configs.smart()
	id, reason := "", ""
	if smart != nil {
		id, reason = smart.id(), configs.reason(smart)
	}
	version, wanted := configs.version(smart)
	used := map[string]string(nil)
	if version != nil {
		used = map[string]string{"version": version.version, "folder": version.folder}
	}
	return map[string]any{
		"configs": list, "smart": id, "reason": reason, "wanted": wanted, "used": used, "chosen": settings.Go,
		"goland": configs.goroot != "", "delve": findDelve() != "", "breakpoints": append([]string{}, settings.Breakpoints...),
	}, nil
}

func without(list []string, item string) []string {
	kept := []string{}
	for _, other := range list {
		if other != item {
			kept = append(kept, other)
		}
	}
	return kept
}
