package audio

import (
	"encoding/binary"
	"errors"
	"fmt"
	"math"
	"os"
	"time"
)

const envelopeStep = 50 * time.Millisecond

type envelope []float64

func (e envelope) at(d time.Duration) float64 {
	i := int(d / envelopeStep)
	if i < 0 || i >= len(e) {
		return 0
	}
	return e[i]
}

func readEnvelope(path string) (envelope, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	bytesPerSecond, samples, err := wavSamples(data)
	if err != nil {
		return nil, fmt.Errorf("audio: %s: %w", path, err)
	}

	step := int(float64(bytesPerSecond)*envelopeStep.Seconds()) &^ 1
	if step == 0 {
		return nil, nil
	}
	var env envelope
	peak := 0.0
	for start := 0; start+1 < len(samples); start += step {
		part := samples[start:min(start+step, len(samples))]
		sum := 0.0
		for i := 0; i+1 < len(part); i += 2 {
			v := float64(int16(binary.LittleEndian.Uint16(part[i:]))) / math.MaxInt16
			sum += v * v
		}
		level := math.Sqrt(sum / float64(len(part)/2))
		env = append(env, level)
		peak = max(peak, level)
	}
	if peak > 0 {
		for i := range env {
			env[i] /= peak
		}
	}
	return env, nil
}

func wavSamples(data []byte) (bytesPerSecond uint32, samples []byte, err error) {
	if len(data) < 12 || string(data[0:4]) != "RIFF" || string(data[8:12]) != "WAVE" {
		return 0, nil, errors.New("not a WAV file")
	}
	for rest := data[12:]; len(rest) >= 8; {
		id, size := string(rest[0:4]), int(binary.LittleEndian.Uint32(rest[4:8]))
		body := rest[8:]
		size = min(size, len(body))
		switch id {
		case "fmt ":
			if size < 16 || binary.LittleEndian.Uint16(body[14:]) != 16 {
				return 0, nil, errors.New("only 16-bit PCM WAV is supported")
			}
			bytesPerSecond = binary.LittleEndian.Uint32(body[8:])
		case "data":
			if bytesPerSecond == 0 {
				return 0, nil, errors.New("bad WAV header")
			}
			return bytesPerSecond, body[:size], nil
		}
		rest = body[min(size+size%2, len(body)):]
	}
	return 0, nil, errors.New("no sound data in WAV file")
}
