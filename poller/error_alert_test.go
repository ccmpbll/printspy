package poller

import (
	"testing"
	"time"

	"github.com/ccmpbll/printspy/models"
)

func TestErrorAlert(t *testing.T) {
	const A, E, I, O, P = models.StateAttention, models.StateError, models.StateIdle, models.StateOffline, models.StatePrinting
	const s, d30 = time.Second, defaultAttentionDelay
	type tk struct {
		state models.PrinterState
		at    time.Duration
	}
	cases := map[string]struct {
		delay time.Duration
		ticks []tk
		want  []bool
	}{
		"boot attention blip":      {d30, []tk{{O, 0}, {A, 5 * s}, {I, 10 * s}}, []bool{false, false, false}},
		"short attention streak":   {d30, []tk{{A, 0}, {A, 10 * s}, {A, 20 * s}, {I, 25 * s}}, []bool{false, false, false, false}},
		"held attention once":      {d30, []tk{{P, 0}, {A, 5 * s}, {A, 20 * s}, {A, 40 * s}, {A, 60 * s}}, []bool{false, false, false, true, false}},
		"one long tick not enough": {d30, []tk{{A, 0}}, []bool{false}},
		"offline keeps streak":     {d30, []tk{{A, 0}, {O, 20 * s}, {A, 35 * s}}, []bool{false, false, true}},
		"long offline restarts":    {d30, []tk{{A, 0}, {O, 2 * s}, {O, 40 * s}, {A, 45 * s}, {A, 60 * s}, {A, 80 * s}}, []bool{false, false, false, false, false, true}},
		"error immediate":          {d30, []tk{{I, 0}, {E, 5 * s}, {E, 10 * s}}, []bool{false, true, false}},
		"error then attention":     {d30, []tk{{E, 0}, {A, 5 * s}, {A, 60 * s}}, []bool{true, false, false}},
		"attention then error":     {d30, []tk{{A, 0}, {E, 5 * s}}, []bool{false, true}},
		"alerted attention, error": {d30, []tk{{A, 0}, {A, 40 * s}, {E, 45 * s}}, []bool{false, true, false}},
		"streaks re-arm":           {d30, []tk{{A, 0}, {A, 40 * s}, {I, 50 * s}, {A, 60 * s}, {A, 100 * s}}, []bool{false, true, false, false, true}},
		"delay 0 alerts at once":   {0, []tk{{I, 0}, {A, 5 * s}, {A, 10 * s}}, []bool{false, true, false}},
		"delay 60s":                {time.Minute, []tk{{A, 0}, {A, 40 * s}, {A, 61 * s}}, []bool{false, false, true}},
	}
	base := time.Now()
	for name, c := range cases {
		pp := &polledPrinter{}
		for i, k := range c.ticks {
			st := &models.PrinterStatus{State: k.state}
			now := base.Add(k.at)
			prev, offFor := pp.advance(st, now)
			if got := pp.errorAlert(prev, st, now, offFor, c.delay); got != c.want[i] {
				t.Errorf("%s: tick %d (%s) alert=%v, want %v", name, i, k.state, got, c.want[i])
			}
		}
	}
}
