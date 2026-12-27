//go:build !windows

package audio

import (
	"fmt"
	"os/exec"
)

func playFile(path string) error {
	if err := exec.Command("afplay", path).Run(); err != nil {
		return fmt.Errorf("audio: play %s: %w", path, err)
	}
	return nil
}
