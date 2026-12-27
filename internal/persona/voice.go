package persona

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"github.com/umenovrauan/kodama/internal/audio"
	"github.com/umenovrauan/kodama/internal/settings"
)

const (
	rootDir = "personas"

	Praise = "praise"
)

type choice struct {
	persona, lang string
}

func (c choice) String() string {
	return fmt.Sprintf("%s (%s)", c.persona, c.lang)
}

func (c choice) avatarPath() string {
	path := filepath.Join(rootDir, c.persona, "avatar.png")
	if _, err := os.Stat(path); err != nil {
		return ""
	}
	return path
}

type Voice struct {
	choices []choice
	player  *audio.Player

	mu      sync.Mutex
	current choice
}

func NewVoice(persona, lang string) (*Voice, error) {
	choices, err := findChoices()
	if err != nil {
		return nil, fmt.Errorf("persona: %w (how to add one: %s)", err, filepath.Join(rootDir, "README.md"))
	}

	var matching []choice
	for _, c := range choices {
		if (persona == "" || c.persona == persona) && (lang == "" || c.lang == lang) {
			matching = append(matching, c)
		}
	}
	if len(matching) == 0 {
		return nil, fmt.Errorf("persona: no persona %q with language %q, available: %s", persona, lang, join(choices))
	}

	current := matching[0]
	saved := settings.Load()
	for _, c := range matching {
		if c.persona == saved.Persona && c.lang == saved.Lang {
			current = c
		}
	}
	return &Voice{choices: choices, player: audio.NewPlayer(), current: current}, nil
}

func findChoices() ([]choice, error) {
	personas, err := folders(rootDir)
	if err != nil {
		return nil, err
	}
	var choices []choice
	for _, persona := range personas {
		langs, err := folders(filepath.Join(rootDir, persona, "voice"))
		if err != nil && !errors.Is(err, os.ErrNotExist) {
			return nil, err
		}
		for _, lang := range langs {
			choices = append(choices, choice{persona, lang})
		}
	}
	if len(choices) == 0 {
		return nil, fmt.Errorf("no voices in %s", rootDir)
	}
	return choices, nil
}

func folders(dir string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if e.IsDir() && !strings.HasPrefix(e.Name(), ".") {
			names = append(names, e.Name())
		}
	}
	return names, nil
}

func join(choices []choice) string {
	names := make([]string, len(choices))
	for i, c := range choices {
		names[i] = c.String()
	}
	return strings.Join(names, ", ")
}

func (v *Voice) selected() choice {
	v.mu.Lock()
	defer v.mu.Unlock()
	return v.current
}

func (v *Voice) Current() string {
	if v == nil {
		return ""
	}
	return v.selected().String()
}

func (v *Voice) AvatarPath() string {
	if v == nil {
		return ""
	}
	return v.selected().avatarPath()
}

func (v *Voice) Choices() []string {
	if v == nil {
		return nil
	}
	var names []string
	for _, c := range v.choices {
		if c.avatarPath() != "" {
			names = append(names, c.String())
		}
	}
	return names
}

func (v *Voice) Choose(name string) error {
	if v == nil {
		return errors.New("persona: no voice")
	}
	for _, c := range v.choices {
		if c.String() != name {
			continue
		}
		v.mu.Lock()
		v.current = c
		v.mu.Unlock()

		v.Say(Praise)
		return settings.Update(func(s *settings.Settings) { s.Persona, s.Lang = c.persona, c.lang })
	}
	return fmt.Errorf("persona: %q not found", name)
}

func (v *Voice) Level() (level float64, speaking bool) {
	if v == nil {
		return 0, false
	}
	return v.player.Level()
}

func (v *Voice) Say(phrases ...string) {
	if v == nil {
		return
	}
	c := v.selected()
	var files []string
	for _, phrase := range phrases {
		file := filepath.Join(rootDir, c.persona, "voice", c.lang, phrase+".wav")
		if _, err := os.Stat(file); err == nil {
			files = append(files, file)
		}
	}
	if len(files) > 0 {
		v.player.Play(files...)
	}
}
