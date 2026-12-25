package main

import (
	"encoding/xml"
	"errors"
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

const (
	application = "app"
	test        = "test"
)

type variable struct{ name, value string }

// Config is one way to start something.
type Config struct {
	kind, name string
	fromGoLand bool
	// folder has the package; all has every package below it too.
	folder string
	all    bool
	// files are only given when they are started without the rest of their package.
	files []string
	// pattern chooses tests.
	pattern string
	// arguments are for the program, and flags for Go, as they are written, with quotes around those with spaces.
	arguments, flags string
	// environment is never shown: passwords can be in there.
	environment []variable
	// working is where the program starts.
	working string
}

func (config *Config) id() string {
	if config.fromGoLand {
		return "goland:" + config.kind + ":" + config.name
	}
	return "found:" + config.kind + ":" + config.folder + ":" + strings.Join(config.files, "|") + ":" + config.pattern
}

// place is what is told behind the name.
func (config *Config) place(top string) string {
	path := config.folder
	if len(config.files) == 1 {
		path = config.files[0]
	}
	relative, err := filepath.Rel(top, path)
	if err != nil || relative == "." {
		return ""
	}
	return relative
}

// Configs is all that can be started in a project.
type Configs struct {
	project  *Project
	settings *Settings
	all      []*Config
	// selected is the one that is chosen in GoLand, or nil.
	selected *Config
	// goroot is the Go that GoLand uses for this project, or an empty text.
	goroot string
}

func newConfigs(top string, settings *Settings) *Configs {
	configs := &Configs{project: readProject(top), settings: settings}
	configs.readGoLand()
	known := map[string]bool{}
	for _, config := range configs.all {
		if config.kind == application && len(config.files) == 0 {
			known[config.folder] = true
		}
	}
	for _, folder := range configs.project.mains {
		// One from GoLand knows more, such as the arguments.
		if !known[folder] {
			configs.all = append(configs.all, configs.found(folder))
		}
	}
	sort.SliceStable(configs.all, func(a, b int) bool {
		one, other := configs.all[a], configs.all[b]
		if one.kind != other.kind {
			return one.kind == application
		}
		return one.name < other.name
	})
	return configs
}

func (configs *Configs) found(folder string) *Config {
	working := configs.project.top
	name := filepath.Base(folder)
	if module := configs.project.moduleOf(folder); module != nil {
		// Where "go run" is called most of the time.
		working = module.folder
		if folder == module.folder {
			name = regexp.MustCompile(`/v\d+$`).ReplaceAllString(module.path, "")
			name = name[strings.LastIndex(name, "/")+1:]
		}
	}
	return &Config{kind: application, name: name, folder: folder, working: working}
}

// ---------- GoLand ----------

type valueOf struct {
	Value string `xml:"value,attr"`
}

type goland struct {
	Type      string  `xml:"type,attr"`
	Name      string  `xml:"name,attr"`
	Default   string  `xml:"default,attr"`
	Kind      valueOf `xml:"kind"`
	Package   valueOf `xml:"package"`
	Directory valueOf `xml:"directory"`
	FilePath  valueOf `xml:"filePath"`
	Working   valueOf `xml:"working_directory"`
	Flags     valueOf `xml:"go_parameters"`
	Arguments valueOf `xml:"parameters"`
	Pattern   valueOf `xml:"pattern"`
	Envs      []struct {
		Name  string `xml:"name,attr"`
		Value string `xml:"value,attr"`
	} `xml:"envs>env"`
}

type component struct {
	Name           string   `xml:"name,attr"`
	Selected       string   `xml:"selected,attr"`
	URL            string   `xml:"url,attr"`
	Configurations []goland `xml:"configuration"`
}

type ideaFile struct {
	Components []component `xml:"component"`
	// A file with one configuration is a component itself.
	component
}

var variableName = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func (configs *Configs) readGoLand() {
	top := configs.project.top
	files := []string{}
	for _, pattern := range []string{".idea/runConfigurations/*.xml", ".run/*.xml"} {
		found, _ := filepath.Glob(filepath.Join(escapeGlob(top), pattern))
		files = append(files, found...)
	}
	files = append(files, filepath.Join(top, ".idea", "workspace.xml"))
	seen := map[string]bool{}
	selected := ""
	for _, path := range files {
		text, err := os.ReadFile(path)
		if err != nil {
			continue
		}
		var file ideaFile
		if xml.Unmarshal(text, &file) != nil {
			continue
		}
		for _, part := range append(file.Components, file.component) {
			if part.Name == "RunManager" && part.Selected != "" {
				selected = part.Selected
			}
			if part.Name == "GOROOT" {
				configs.goroot = real(configs.fill(strings.TrimPrefix(part.URL, "file://")))
			}
			for _, item := range part.Configurations {
				config := configs.ofGoLand(item)
				if config != nil && !seen[config.id()] {
					seen[config.id()] = true
					configs.all = append(configs.all, config)
				}
			}
		}
	}
	for _, config := range configs.all {
		// Such as "Go Build.api". A test is never started by a button that promises the application.
		if config.kind == application && (selected == "Go Build."+config.name || selected == "Go Application."+config.name) {
			configs.selected = config
		}
	}
}

// escapeGlob keeps brackets and stars in the name of a folder from having a meaning.
func escapeGlob(path string) string {
	return regexp.MustCompile(`[*?\[\\]`).ReplaceAllString(path, `\$0`)
}

func real(path string) string {
	if found, err := filepath.EvalSymlinks(path); err == nil {
		return found
	}
	return path
}

func (configs *Configs) fill(text string) string {
	home, _ := os.UserHomeDir()
	return strings.NewReplacer("$PROJECT_DIR$", configs.project.top, "$USER_HOME$", home, "$MODULE_DIR$", configs.project.top).Replace(text)
}

func (configs *Configs) ofGoLand(item goland) *Config {
	if item.Default == "true" {
		return nil
	}
	config := &Config{
		name: item.Name, fromGoLand: true, working: configs.fill(item.Working.Value),
		arguments: configs.fill(item.Arguments.Value), flags: configs.fill(item.Flags.Value),
	}
	switch item.Type {
	case "GoApplicationRunConfiguration":
		config.kind = application
	case "GoTestRunConfiguration":
		config.kind = test
		config.pattern = item.Pattern.Value
	default:
		return nil
	}
	if config.working == "" {
		config.working = configs.project.top
	}
	for _, env := range item.Envs {
		if variableName.MatchString(env.Name) {
			config.environment = append(config.environment, variable{env.Name, configs.fill(env.Value)})
		}
	}
	switch item.Kind.Value {
	case "FILE":
		for _, path := range strings.Split(configs.fill(item.FilePath.Value), "|") {
			path = real(path)
			if _, err := os.Stat(path); err != nil {
				return nil
			}
			config.files = append(config.files, path)
			config.folder = filepath.Dir(path)
		}
		if config.kind == test {
			// The tests of a file need the rest of the package.
			config.pattern = testsIn(config.files)
			config.files = nil
		}
	case "DIRECTORY":
		config.folder = real(configs.fill(item.Directory.Value))
		config.all = config.kind == test
	default:
		config.folder = configs.project.folderOf(strings.TrimSuffix(item.Package.Value, "/..."))
		config.all = strings.HasSuffix(item.Package.Value, "/...")
	}
	// A configuration can be older than the code.
	if info, err := os.Stat(config.folder); config.folder == "" || err != nil || !info.IsDir() || !isIn(config.folder, configs.project.top) {
		return nil
	}
	return config
}

// ---------- choosing ----------

func (configs *Configs) get(id string) *Config {
	for _, config := range configs.all {
		if config.id() == id {
			return config
		}
	}
	return nil
}

func (configs *Configs) applications() []*Config {
	found := []*Config{}
	for _, config := range configs.all {
		if config.kind == application {
			found = append(found, config)
		}
	}
	return found
}

// smart is what is started when nothing was chosen, or nil.
func (configs *Configs) smart() *Config {
	if last := configs.get(configs.settings.Last); last != nil {
		return last
	}
	if configs.selected != nil {
		return configs.selected
	}
	return configs.best(configs.applications())
}

func (configs *Configs) reason(smart *Config) string {
	switch {
	case smart.id() == configs.settings.Last:
		return "started last"
	case smart == configs.selected:
		return "chosen in GoLand"
	case len(configs.applications()) == 1:
		return "the only application"
	}
	return "fits best"
}

func (configs *Configs) best(from []*Config) *Config {
	var best *Config
	for _, config := range from {
		if best == nil || configs.rank(config) < configs.rank(best) {
			best = config
		}
	}
	return best
}

var (
	helpers = regexp.MustCompile(`(?i)(^|/)(tools?|examples?|scripts?|hack|internal|gen|generators?|testutils?)(/|$)`)
	servers = regexp.MustCompile(`(?i)(api|server|app|web|service|gateway)`)
)

// rank is lower for what fits better: what is called like the repository, and what serves something.
func (configs *Configs) rank(config *Config) string {
	place := config.place(configs.project.top)
	name := strings.ToLower(filepath.Base(config.folder))
	kind := "2"
	switch {
	case helpers.MatchString(place):
		kind = "3"
	case place == "" || name == strings.ToLower(filepath.Base(configs.project.top)):
		kind = "0"
	case servers.MatchString(name):
		kind = "1"
	}
	if !config.fromGoLand {
		return kind + "1" + place
	}
	return kind + "0" + place
}

// forFile is what fits best for a file: its tests, its own main, or an application that uses its package.
func (configs *Configs) forFile(path string) (*Config, error) {
	folder := filepath.Dir(path)
	if strings.HasSuffix(path, "_test.go") {
		pattern := testsIn([]string{path})
		if pattern == "" {
			return nil, errors.New("there are no tests in this file")
		}
		return &Config{kind: test, name: filepath.Base(path), folder: folder, pattern: pattern, working: folder}, nil
	}
	fitting := []*Config{}
	for _, config := range configs.applications() {
		if len(config.files) == 0 && config.folder == folder || len(config.files) == 1 && config.files[0] == path {
			fitting = append(fitting, config)
		}
	}
	if len(fitting) == 0 && fileHasMain(path) {
		// Such as one with "//go:build ignore", which is a program of its own.
		return &Config{kind: application, name: filepath.Base(path), folder: folder, files: []string{path}, working: folder}, nil
	}
	if len(fitting) == 0 {
		for _, config := range configs.applications() {
			if configs.project.uses(config.folder, folder, map[string]bool{}) {
				fitting = append(fitting, config)
			}
		}
	}
	smart := configs.smart()
	for _, config := range fitting {
		if config == smart {
			return config, nil
		}
	}
	if best := configs.best(fitting); best != nil {
		return best, nil
	}
	return nil, errors.New("nothing was found that starts this file: it has no main, is no test, and no application uses its package")
}

// testsIn is a pattern for the tests, examples and fuzz tests in some files, or an empty text.
func testsIn(paths []string) string {
	names := []string{}
	for _, path := range paths {
		file, _ := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
		if file == nil {
			continue
		}
		for _, declaration := range file.Decls {
			function, is := declaration.(*ast.FuncDecl)
			if is && function.Recv == nil && regexp.MustCompile(`^(Test|Example|Fuzz)`).MatchString(function.Name.Name) && function.Name.Name != "TestMain" {
				names = append(names, function.Name.Name)
			}
		}
	}
	if len(names) == 0 {
		return ""
	}
	return "^(" + strings.Join(names, "|") + ")$"
}

// version is the Go for a configuration, and what its module asks for.
func (configs *Configs) version(config *Config) (*Version, string) {
	var module *Module
	if config != nil {
		module = configs.project.moduleOf(config.folder)
	} else if len(configs.project.modules) > 0 {
		module = configs.project.modules[0]
	}
	wanted := wantedBy(configs.project, module)
	return chooseVersion(configs.settings.Go, configs.goroot, wanted), wanted
}
