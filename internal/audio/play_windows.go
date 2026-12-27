package audio

import (
	"fmt"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	sndNoDefault = 0x0002
	sndFilename  = 0x00020000
)

var procPlaySoundW = windows.NewLazySystemDLL("winmm.dll").NewProc("PlaySoundW")

func playFile(path string) error {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil {
		return fmt.Errorf("audio: %w", err)
	}
	ok, _, _ := procPlaySoundW.Call(uintptr(unsafe.Pointer(name)), 0, sndFilename|sndNoDefault)
	if ok == 0 {
		return fmt.Errorf("audio: cannot play %s", path)
	}
	return nil
}
