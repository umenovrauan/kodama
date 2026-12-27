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
	ID           string             `json:"id"`
	Name         string             `json:"name"`
	Length       float64            `json:"length_m"`
	ReferenceLap map[string]float64 `json:"reference_lap_s"`
	Corners      []Corner           `json:"corners"`
}

type Corner struct {
	Number    string               `json:"number"`
	Name      string               `json:"name"`
	Direction string               `json:"direction"`
	Reference map[string]Reference `json:"reference"`
}

type Reference struct {
	StartM    float64 `json:"start_m"`
	StartS    float64 `json:"start_s"`
	BrakeM    float64 `json:"brake_m"`
	BrakeKmh  float64 `json:"brake_kmh"`
	ApexM     float64 `json:"apex_m"`
	MinKmh    float64 `json:"min_kmh"`
	ThrottleM float64 `json:"throttle_m"`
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
