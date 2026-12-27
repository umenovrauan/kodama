package telemetry

import (
	"time"
)

const (
	FrontLeft = iota
	FrontRight
	RearLeft
	RearRight
)

type Wheels [4]float64

type Point struct {
	X, Y, Z float64
}

type Frame struct {
	At       time.Time
	TrackPos float64
	Speed    float64
	Throttle float64
	Brake    float64
	Steer    float64
	Gear     int
	Lap      int
	LapTime  time.Duration
	Invalid  bool
	Position Point

	Fuel      float64
	BrakeBias float64
	TC        float64
	ABS       float64
	TCLevel   int
	TCCut     int
	ABSLevel  int
	AirTemp   float64
	RoadTemp  float64

	TyreTemp         Wheels
	TyrePressure     Wheels
	BrakeTemp        Wheels
	WheelSlip        Wheels
	SlipRatio        Wheels
	SlipAngle        Wheels
	SuspensionTravel Wheels
}

type Session struct {
	Track     string
	Car       string
	MaxRPM    int
	SMVersion string
}
