package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
)

// Version is a Go on this Mac, as common.sh found it.
type Version struct{ source, version, folder string }

func versions() []Version {
	found := []Version{}
	for _, line := range strings.Split(os.Getenv("AIO_VERSIONS"), "\n") {
		if fields := strings.Split(line, "\t"); len(fields) == 3 {
			found = append(found, Version{fields[0], fields[1], fields[2]})
		}
	}
	return found
}

var numbers = regexp.MustCompile(`\d+`)

// compare looks at the first three numbers, so that 1.22 is the same as 1.22.0.
func compare(a, b string) int {
	left, right := numbers.FindAllString(a, 3), numbers.FindAllString(b, 3)
	for index := 0; index < 3; index++ {
		one, other := 0, 0
		if index < len(left) {
			one, _ = strconv.Atoi(left[index])
		}
		if index < len(right) {
			other, _ = strconv.Atoi(right[index])
		}
		if one != other {
			return one - other
		}
	}
	return 0
}

// release is 1.22 for 1.22.3.
func release(version string) string {
	parts := strings.SplitN(version, ".", 3)
	if len(parts) < 2 {
		return version
	}
	return parts[0] + "." + numbers.FindString(parts[1])
}

var (
	goLine        = regexp.MustCompile(`(?m)^go\s+([0-9][\w.]*)`)
	toolchainLine = regexp.MustCompile(`(?m)^toolchain\s+go([0-9][\w.]*)`)
)

// wantedBy is the version that go.work or else go.mod asks for, or an empty text.
func wantedBy(project *Project, module *Module) string {
	files := []string{}
	if project.work != "" {
		files = append(files, project.work)
	}
	if module != nil {
		files = append(files, filepath.Join(module.folder, "go.mod"))
	}
	for _, file := range files {
		text, err := os.ReadFile(file)
		if err != nil {
			continue
		}
		for _, line := range []*regexp.Regexp{toolchainLine, goLine} {
			if found := line.FindSubmatch(text); found != nil {
				return string(found[1])
			}
		}
	}
	return ""
}

// chooseVersion takes the one that was chosen, by hand or in GoLand; or the newest of the release that the project
// is written for; or the one of a terminal; or the next newer one. Go itself gets a newer one when none is enough.
func chooseVersion(chosen, goland, wanted string) *Version {
	all := versions()
	for _, folder := range []string{chosen, goland} {
		for index := range all {
			if folder != "" && all[index].folder == folder {
				return &all[index]
			}
		}
	}
	// GoLand can use one in a folder of its own.
	if text, err := os.ReadFile(filepath.Join(goland, "VERSION")); goland != "" && err == nil && strings.HasPrefix(string(text), "go") {
		if _, err := os.Stat(filepath.Join(goland, "bin", "go")); err == nil {
			return &Version{"GoLand", strings.TrimPrefix(strings.Fields(string(text))[0], "go"), goland}
		}
	}
	var best *Version
	better := func(fits func(Version) bool, isBetter func(a, b string) bool) *Version {
		best = nil
		for index := range all {
			if fits(all[index]) && (best == nil || isBetter(all[index].version, best.version)) {
				best = &all[index]
			}
		}
		return best
	}
	newer := func(a, b string) bool { return compare(a, b) > 0 }
	older := func(a, b string) bool { return compare(a, b) < 0 }
	enough := func(version Version) bool { return compare(version.version, wanted) >= 0 }
	if wanted != "" {
		if found := better(func(version Version) bool { return enough(version) && release(version.version) == release(wanted) }, newer); found != nil {
			return found
		}
	}
	for index := range all {
		if all[index].source == "Terminal" && (wanted == "" || enough(all[index])) {
			return &all[index]
		}
	}
	if wanted != "" {
		if found := better(enough, older); found != nil {
			return found
		}
	}
	return better(func(Version) bool { return true }, newer)
}
