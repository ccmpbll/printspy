package poller

import (
	"testing"
	"time"

	"github.com/ccmpbll/printspy/models"
)

func TestErrorAlert(t *testing.T) {
	const A, E, I, O, P = models.StateAttention, models.StateError, models.StateIdle, models.StateOffline, models.StatePrinting
	type tk struct {
		state models.PrinterState
		at    time.Duration
	}
	cases := map[string]struct {
		ticks []tk
		want  []bool
	}{
		"boot attention blip":      {[]tk{{O, 0}, {A, 5 * time.Second}, {I, 10 * time.Second}}, []bool{false, false, false}},
		"short attention streak":   {[]tk{{A, 0}, {A, 10 * time.Second}, {A, 20 * time.Second}, {I, 25 * time.Second}}, []bool{false, false, false, false}},
		"held attention once":      {[]tk{{P, 0}, {A, 5 * time.Second}, {A, 20 * time.Second}, {A, 40 * time.Second}, {A, 60 * time.Second}}, []bool{false, false, false, true, false}},
		"one long tick not enough": {[]tk{{A, 0}}, []bool{false}},
		"offline keeps streak":     {[]tk{{A, 0}, {O, 20 * time.Second}, {A, 35 * time.Second}}, []bool{false, false, true}},
		"error immediate":          {[]tk{{I, 0}, {E, 5 * time.Second}, {E, 10 * time.Second}}, []bool{false, true, false}},
		"error then attention":     {[]tk{{E, 0}, {A, 5 * time.Second}, {A, 60 * time.Second}}, []bool{true, false, false}},
		"attention then error":     {[]tk{{A, 0}, {E, 5 * time.Second}}, []bool{false, false}},
		"streaks re-arm":           {[]tk{{A, 0}, {A, 40 * time.Second}, {I, 50 * time.Second}, {A, 60 * time.Second}, {A, 100 * time.Second}}, []bool{false, true, false, false, true}},
	}
	base := time.Now()
	for name, c := range cases {
		pp := &polledPrinter{}
		for i, k := range c.ticks {
			st := &models.PrinterStatus{State: k.state}
			now := base.Add(k.at)
			prev, _ := pp.advance(st, now)
			if got := pp.errorAlert(prev, st, now); got != c.want[i] {
				t.Errorf("%s: tick %d (%s) alert=%v, want %v", name, i, k.state, got, c.want[i])
			}
		}
	}
}
