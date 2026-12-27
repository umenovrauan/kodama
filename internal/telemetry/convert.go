package telemetry

import (
	"time"
	"unicode/utf16"
)

func toFrame(p *pagePhysics, g *pageGraphics, at time.Time) Frame {
	return Frame{
		At:       at,
		TrackPos: float64(g.NormalizedCarPosition),
		Speed:    float64(p.SpeedKmh) / 3.6,
		Throttle: float64(p.Gas),
		Brake:    float64(p.Brake),
		Steer:    float64(p.SteerAngle),
		Gear:     int(p.Gear) - 1,
		Lap:      int(g.CompletedLaps) + 1,
		LapTime:  time.Duration(g.ICurrentTime) * time.Millisecond,
		Invalid:  g.IsValidLap == 0,
		Position: playerPosition(g),

		Fuel:      float64(p.Fuel),
		BrakeBias: float64(p.BrakeBias),
		TC:        float64(p.TractionControl),
		ABS:       float64(p.Abs),
		TCLevel:   int(g.TractionControl),
		TCCut:     int(g.TractionContolCut),
		ABSLevel:  int(g.Abs),
		AirTemp:   float64(p.AirTemperature),
		RoadTemp:  float64(p.RoadTemperature),

		TyreTemp:         toWheels(p.TireCoreTemperature),
		TyrePressure:     toWheels(p.WheelPressure),
		BrakeTemp:        toWheels(p.BrakeTemperature),
		WheelSlip:        toWheels(p.WheelSlip),
		SlipRatio:        toWheels(p.SlipRatio),
		SlipAngle:        toWheels(p.SlipAngle),
		SuspensionTravel: toWheels(p.SuspensionTravel),
	}
}

func playerPosition(g *pageGraphics) Point {
	for i, id := range g.CarID {
		if i < int(g.ActiveCars) && id == g.PlayerCarID {
			c := g.CarCordinates[i]
			return Point{X: float64(c[0]), Y: float64(c[1]), Z: float64(c[2])}
		}
	}
	return Point{}
}

func toWheels(v [4]float32) Wheels {
	var w Wheels
	for i, x := range v {
		w[i] = float64(x)
	}
	return w
}

func toSession(s *pageStatic) Session {
	return Session{
		Track:     wstr(s.Track[:]),
		Car:       wstr(s.CarModel[:]),
		MaxRPM:    int(s.MaxRpm),
		SMVersion: wstr(s.SmVersion[:]),
	}
}

func wstr(b []uint16) string {
	for i, c := range b {
		if c == 0 {
			b = b[:i]
			break
		}
	}
	return string(utf16.Decode(b))
}
