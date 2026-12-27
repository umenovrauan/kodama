package persona

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/umenovrauan/kodama/internal/audio"
)

const (
	rootDir = "personas"

	Praise = "praise"
)

type Voice struct {
	Persona string
	Lang    string

	dir    string
	player *audio.Player
}

func NewVoice(name, lang string) (*Voice, error) {
	name, err := choose(rootDir, name)
	if err != nil {
		return nil, fmt.Errorf("persona: %w (how to add one: %s)", err, filepath.Join(rootDir, "README.md"))
	}
	voiceDir := filepath.Join(rootDir, name, "voice")
	lang, err = choose(voiceDir, lang)
	if err != nil {
		return nil, fmt.Errorf("persona: %s has no voice: %w", name, err)
	}
	return &Voice{
		Persona: name,
		Lang:    lang,
		dir:     filepath.Join(voiceDir, lang),
		player:  audio.NewPlayer(),
	}, nil
}

func AvatarPath(name string) string {
	name, err := choose(rootDir, name)
	if err != nil {
		return ""
	}
	path := filepath.Join(rootDir, name, "avatar.png")
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

func (v *Voice) Level() (level float64, speaking bool) {
	if v == nil {
		return 0, false
	}
	return v.player.Level()
}

func choose(dir, want string) (string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return "", err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	if len(names) == 0 {
		return "", fmt.Errorf("%s is empty", dir)
	}
	if want == "" {
		return names[0], nil
	}
	if !slices.Contains(names, want) {
		return "", fmt.Errorf("%q not found in %s, available: %s", want, dir, strings.Join(names, ", "))
	}
	return want, nil
}

func (v *Voice) Say(phrases ...string) {
	if v == nil {
		return
	}
	var files []string
	for _, phrase := range phrases {
		file := filepath.Join(v.dir, phrase+".wav")
		if _, err := os.Stat(file); err == nil {
			files = append(files, file)
		}
	}
	if len(files) > 0 {
		v.player.Play(files...)
	}
}
