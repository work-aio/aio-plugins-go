package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// Settings is what was chosen for a project. It is kept out of the project, so that nobody commits it.
type Settings struct {
	file string
	// Go is the folder of the version that was chosen by hand.
	Go   string `json:"go"`
	Last string `json:"last"`
	// Changed has what differs from a configuration, by its id and the name of the field.
	Changed     map[string]map[string]string `json:"changed"`
	Breakpoints []string                     `json:"breakpoints"`
}

var data = os.Getenv("AIO_DATA")

func hash(text string) string {
	sum := sha256.Sum256([]byte(text))
	return hex.EncodeToString(sum[:12])
}

func readSettings(top string) (*Settings, error) {
	settings := &Settings{file: filepath.Join(data, "projects", hash(top)+".json"), Changed: map[string]map[string]string{}}
	text, err := os.ReadFile(settings.file)
	if errors.Is(err, fs.ErrNotExist) {
		return settings, nil
	}
	if err != nil {
		return nil, err
	}
	return settings, json.Unmarshal(text, settings)
}

func (settings *Settings) save() error {
	text, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(settings.file), 0o700); err != nil {
		return err
	}
	next, err := os.CreateTemp(filepath.Dir(settings.file), "new")
	if err != nil {
		return err
	}
	_, err = next.Write(text)
	if err := errors.Join(err, next.Close()); err != nil {
		return err
	}
	return os.Rename(next.Name(), settings.file)
}

var fieldNames = []string{"arguments", "flags"}

// fields has nil for what was not changed, which is not the same as an empty text.
func (settings *Settings) fields(id string) map[string]*string {
	own := map[string]*string{}
	for _, name := range fieldNames {
		own[name] = nil
		if value, is := settings.Changed[id][name]; is {
			own[name] = &value
		}
	}
	return own
}

func (settings *Settings) setField(id, name string, value *string) {
	if value == nil {
		delete(settings.Changed[id], name)
		return
	}
	if settings.Changed == nil {
		settings.Changed = map[string]map[string]string{}
	}
	if settings.Changed[id] == nil {
		settings.Changed[id] = map[string]string{}
	}
	settings.Changed[id][name] = *value
}
