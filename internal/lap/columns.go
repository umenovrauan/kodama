package lap

import (
	"slices"
	"strconv"
	"time"

	"github.com/umenovrauan/kodama/internal/telemetry"
)

type frame = telemetry.Frame

type column struct {
	name     string
	required bool
	format   func(*frame) string
	parse    func(*frame, string) error
}

var columns = slices.Concat(
	required(
		timeColumn("t_ms"),
		intColumn("lap", func(f *frame) *int { return &f.Lap }),
		floatColumn("pos", 6, func(f *frame) *float64 { return &f.TrackPos }),
		floatColumn("speed", 3, func(f *frame) *float64 { return &f.Speed }),
		floatColumn("throttle", 4, func(f *frame) *float64 { return &f.Throttle }),
		floatColumn("brake", 4, func(f *frame) *float64 { return &f.Brake }),
		floatColumn("steer", 4, func(f *frame) *float64 { return &f.Steer }),
		intColumn("gear", func(f *frame) *int { return &f.Gear }),
		durationColumn("lap_time_ms", func(f *frame) *time.Duration { return &f.LapTime }),
	),
	[]column{
		boolColumn("invalid", func(f *frame) *bool { return &f.Invalid }),
		floatColumn("x", 3, func(f *frame) *float64 { return &f.Position.X }),
		floatColumn("y", 3, func(f *frame) *float64 { return &f.Position.Y }),
		floatColumn("z", 3, func(f *frame) *float64 { return &f.Position.Z }),
		floatColumn("fuel", 2, func(f *frame) *float64 { return &f.Fuel }),
		floatColumn("brake_bias", 4, func(f *frame) *float64 { return &f.BrakeBias }),
		floatColumn("tc", 3, func(f *frame) *float64 { return &f.TC }),
		floatColumn("abs", 3, func(f *frame) *float64 { return &f.ABS }),
		intColumn("tc_level", func(f *frame) *int { return &f.TCLevel }),
		intColumn("tc_cut", func(f *frame) *int { return &f.TCCut }),
		intColumn("abs_level", func(f *frame) *int { return &f.ABSLevel }),
		floatColumn("air_temp", 1, func(f *frame) *float64 { return &f.AirTemp }),
		floatColumn("road_temp", 1, func(f *frame) *float64 { return &f.RoadTemp }),
	},
	wheelColumns("tyre_temp", 1, func(f *frame) *telemetry.Wheels { return &f.TyreTemp }),
	wheelColumns("tyre_pressure", 2, func(f *frame) *telemetry.Wheels { return &f.TyrePressure }),
	wheelColumns("brake_temp", 1, func(f *frame) *telemetry.Wheels { return &f.BrakeTemp }),
	wheelColumns("wheel_slip", 4, func(f *frame) *telemetry.Wheels { return &f.WheelSlip }),
	wheelColumns("slip_ratio", 4, func(f *frame) *telemetry.Wheels { return &f.SlipRatio }),
	wheelColumns("slip_angle", 4, func(f *frame) *telemetry.Wheels { return &f.SlipAngle }),
	wheelColumns("susp_travel", 5, func(f *frame) *telemetry.Wheels { return &f.SuspensionTravel }),
)

func required(cols ...column) []column {
	for i := range cols {
		cols[i].required = true
	}
	return cols
}

func timeColumn(name string) column {
	return column{
		name: name,
		format: func(f *frame) string {
			return strconv.FormatInt(f.At.Sub(time.Time{}).Milliseconds(), 10)
		},
		parse: func(f *frame, s string) error {
			ms, err := strconv.ParseInt(s, 10, 64)
			f.At = time.Time{}.Add(time.Duration(ms) * time.Millisecond)
			return err
		},
	}
}

func durationColumn(name string, field func(*frame) *time.Duration) column {
	return column{
		name: name,
		format: func(f *frame) string {
			return strconv.FormatInt(field(f).Milliseconds(), 10)
		},
		parse: func(f *frame, s string) error {
			ms, err := strconv.ParseInt(s, 10, 64)
			*field(f) = time.Duration(ms) * time.Millisecond
			return err
		},
	}
}

func intColumn(name string, field func(*frame) *int) column {
	return column{
		name:   name,
		format: func(f *frame) string { return strconv.Itoa(*field(f)) },
		parse: func(f *frame, s string) (err error) {
			*field(f), err = strconv.Atoi(s)
			return err
		},
	}
}

func floatColumn(name string, digits int, field func(*frame) *float64) column {
	return column{
		name:   name,
		format: func(f *frame) string { return strconv.FormatFloat(*field(f), 'f', digits, 64) },
		parse: func(f *frame, s string) (err error) {
			*field(f), err = strconv.ParseFloat(s, 64)
			return err
		},
	}
}

func boolColumn(name string, field func(*frame) *bool) column {
	return column{
		name: name,
		format: func(f *frame) string {
			if *field(f) {
				return "1"
			}
			return "0"
		},
		parse: func(f *frame, s string) (err error) {
			*field(f), err = strconv.ParseBool(s)
			return err
		},
	}
}

func wheelColumns(name string, digits int, field func(*frame) *telemetry.Wheels) []column {
	suffixes := [4]string{
		telemetry.FrontLeft:  "_fl",
		telemetry.FrontRight: "_fr",
		telemetry.RearLeft:   "_rl",
		telemetry.RearRight:  "_rr",
	}
	cols := make([]column, len(suffixes))
	for i, suffix := range suffixes {
		cols[i] = floatColumn(name+suffix, digits, func(f *frame) *float64 { return &field(f)[i] })
	}
	return cols
}
