package track

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"strings"
	"sync"
)

//go:embed tracks.json
var tracksJSON []byte

type Track struct {
	ID      string   `json:"id"`
	Name    string   `json:"name"`
	Length  float64  `json:"length_m"`
	Corners []Corner `json:"corners"`
}

type Corner struct {
	Number    string `json:"number"`
	Name      string `json:"name"`
	Direction string `json:"direction"`
}

var All = sync.OnceValues(func() ([]Track, error) {
	var tracks []Track
	if err := json.Unmarshal(tracksJSON, &tracks); err != nil {
		return nil, fmt.Errorf("track: read tracks.json: %w", err)
	}
	return tracks, nil
})

func Find(id string) (Track, error) {
	tracks, err := All()
	if err != nil {
		return Track{}, err
	}
	for _, t := range tracks {
		if strings.EqualFold(t.ID, id) {
			return t, nil
		}
	}
	return Track{}, fmt.Errorf("track: unknown track %q", id)
}
