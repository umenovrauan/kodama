package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"log"
	"os"
	"path/filepath"
)

type Settings struct {
	Persona string    `json:"persona,omitempty"`
	Lang    string    `json:"lang,omitempty"`
	Avatar  *Position `json:"avatar,omitempty"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func Load() Settings {
	var s Settings
	path, err := file()
	if err != nil {
		return s
	}
	data, err := os.ReadFile(path)
	if err == nil {
		err = json.Unmarshal(data, &s)
	}
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		log.Println("settings:", err)
		return Settings{}
	}
	return s
}

func Update(change func(*Settings)) error {
	path, err := file()
	if err != nil {
		return err
	}
	s := Load()
	change(&s)
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, data, 0o644)
}

func file() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(dir, "kodama", "settings.json"), nil
}
