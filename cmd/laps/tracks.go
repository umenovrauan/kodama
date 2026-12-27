package main

import (
	"errors"
	"fmt"

	"github.com/umenovrauan/kodama/internal/track"
)

func showTracks(args []string) error {
	switch len(args) {
	case 0:
		return listTracks()
	case 1:
		return showTrack(args[0])
	default:
		return errors.New("tracks: at most one track id expected")
	}
}

func listTracks() error {
	tracks, err := track.All()
	if err != nil {
		return err
	}
	for _, t := range tracks {
		fmt.Printf("%-16s %6s m  corners %2d  %s\n", t.ID, orUnknown(t.Length), len(t.Corners), t.Name)
	}
	return nil
}

func showTrack(id string) error {
	t, err := track.Find(id)
	if err != nil {
		return err
	}
	fmt.Printf("%s, %s m\n", t.Name, orUnknown(t.Length))
	for _, c := range t.Corners {
		fmt.Printf("%3s  %-12s %s\n", orUnknown(c.Number), orUnknown(c.Direction), c.Name)
	}
	return nil
}

func orUnknown[T comparable](v T) string {
	var zero T
	if v == zero {
		return "?"
	}
	return fmt.Sprint(v)
}
