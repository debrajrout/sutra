package engine

import (
	"testing"
	"time"

	"github.com/debrajrout/sutra/sdk/api"
)

func TestCronNext(t *testing.T) {
	c, err := compileSpec(api.ScheduleSpec{Cron: "30 9 * * *", Timezone: "Asia/Kolkata"}, time.Now())
	if err != nil {
		t.Fatal(err)
	}
	from := time.Date(2026, 11, 17, 0, 0, 0, 0, time.UTC) // 05:30 IST
	n, ok := c.next(from)
	if !ok || !n.Equal(time.Date(2026, 11, 17, 4, 0, 0, 0, time.UTC)) { // 09:30 IST
		t.Fatalf("got %v", n)
	}
}

func TestIntervalNext(t *testing.T) {
	anchor := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c, _ := compileSpec(api.ScheduleSpec{Interval: api.Duration(15 * time.Minute), StartAt: &anchor}, time.Now())
	n, _ := c.next(anchor.Add(16 * time.Minute))
	if !n.Equal(anchor.Add(30 * time.Minute)) {
		t.Fatalf("got %v", n)
	}
	n, _ = c.next(anchor.Add(-time.Hour))
	if !n.Equal(anchor) {
		t.Fatalf("before start: got %v", n)
	}
	end := anchor.Add(time.Hour)
	c, _ = compileSpec(api.ScheduleSpec{Interval: api.Duration(15 * time.Minute), StartAt: &anchor, EndAt: &end}, time.Now())
	if _, ok := c.next(end); ok {
		t.Fatal("past end should have no next")
	}
}

func TestCountFires(t *testing.T) {
	first := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	end := first.Add(3 * time.Hour)
	// The local clock reads 01:30 twice when New York leaves daylight saving time.
	fallBack := time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC)
	for _, tc := range []struct {
		name           string
		spec           api.ScheduleSpec
		first, through time.Time
		want           int64
	}{
		{"no missed fires", api.ScheduleSpec{Interval: api.Duration(time.Hour)}, first, first.Add(-time.Minute), 0},
		{"hourly through 23:00", api.ScheduleSpec{Interval: api.Duration(time.Hour)}, first, first.Add(22 * time.Hour), 23},
		{"between fires", api.ScheduleSpec{Interval: api.Duration(90 * time.Second)}, first, first.Add(4 * time.Minute), 3},
		{"inclusive end", api.ScheduleSpec{Interval: api.Duration(time.Hour), EndAt: &end}, first, first.Add(24 * time.Hour), 4},
		{"repeated hour", api.ScheduleSpec{Cron: "30 1 * * *", Timezone: "America/New_York"}, fallBack, fallBack.Add(time.Hour), 2},
		{"fixed delay", api.ScheduleSpec{Cron: "@every 1s"}, first, first.Add(7 * 24 * time.Hour), 604801},
		{"one second short of a week", api.ScheduleSpec{Cron: "* * * * *"}, first, first.Add(7*24*time.Hour - time.Second), 10_080},
		{"one week across a repeated hour", api.ScheduleSpec{Cron: "* * * * *", Timezone: "America/New_York"}, fallBack, fallBack.Add(7 * 24 * time.Hour), 10_081},
		{"cron limit", api.ScheduleSpec{Cron: "* * * * *"}, first, first.Add(8 * 24 * time.Hour), maxSkippedCronFires},
	} {
		t.Run(tc.name, func(t *testing.T) {
			c, err := compileSpec(tc.spec, tc.first)
			if err != nil {
				t.Fatal(err)
			}
			if got := c.countFires(tc.first, tc.through); got != tc.want {
				t.Fatalf("got %d fires, want %d", got, tc.want)
			}
		})
	}
}

func TestCronDST(t *testing.T) {
	cases := []struct {
		name string
		cron string
		tz   string
		from time.Time
		want time.Time
	}{
		{
			name: "spring gap skips nonexistent day",
			cron: "30 2 * * *",
			tz:   "America/New_York",
			from: time.Date(2026, 3, 7, 8, 0, 0, 0, time.UTC),  // 2026-03-07 03:00 EST
			want: time.Date(2026, 3, 9, 6, 30, 0, 0, time.UTC), // 2026-03-09 02:30 EDT
		},
		{
			name: "autumn repeat first fire",
			cron: "30 1 * * *",
			tz:   "America/New_York",
			from: time.Date(2026, 11, 1, 4, 0, 0, 0, time.UTC),  // 2026-11-01 00:00 EDT
			want: time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC), // 2026-11-01 01:30 EDT
		},
		{
			name: "autumn repeat second fire",
			cron: "30 1 * * *",
			tz:   "America/New_York",
			from: time.Date(2026, 11, 1, 5, 30, 0, 0, time.UTC), // 2026-11-01 01:30 EDT
			want: time.Date(2026, 11, 1, 6, 30, 0, 0, time.UTC), // 2026-11-01 01:30 EST
		},
		{
			name: "hourly across spring gap",
			cron: "0 * * * *",
			tz:   "America/New_York",
			from: time.Date(2026, 3, 8, 6, 0, 0, 0, time.UTC), // 2026-03-08 01:00 EST
			want: time.Date(2026, 3, 8, 7, 0, 0, 0, time.UTC), // 2026-03-08 03:00 EDT
		},
		{
			name: "hourly across autumn repeat first",
			cron: "0 * * * *",
			tz:   "America/New_York",
			from: time.Date(2026, 11, 1, 5, 0, 0, 0, time.UTC), // 2026-11-01 01:00 EDT
			want: time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC), // 2026-11-01 01:00 EST
		},
		{
			name: "hourly across autumn repeat second",
			cron: "0 * * * *",
			tz:   "America/New_York",
			from: time.Date(2026, 11, 1, 6, 0, 0, 0, time.UTC), // 2026-11-01 01:00 EST
			want: time.Date(2026, 11, 1, 7, 0, 0, 0, time.UTC), // 2026-11-01 02:00 EST
		},
		{
			name: "utc spring unaffected",
			cron: "30 2 * * *",
			tz:   "UTC",
			from: time.Date(2026, 3, 7, 3, 0, 0, 0, time.UTC),
			want: time.Date(2026, 3, 8, 2, 30, 0, 0, time.UTC),
		},
		{
			name: "utc autumn unaffected",
			cron: "30 1 * * *",
			tz:   "UTC",
			from: time.Date(2026, 11, 1, 1, 30, 0, 0, time.UTC),
			want: time.Date(2026, 11, 2, 1, 30, 0, 0, time.UTC),
		},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			c, err := compileSpec(api.ScheduleSpec{Cron: tc.cron, Timezone: tc.tz}, tc.from)
			if err != nil {
				t.Fatal(err)
			}
			got, ok := c.next(tc.from)
			if !ok || !got.Equal(tc.want) {
				t.Fatalf("next(%v) = %v (ok=%v), want %v", tc.from, got, ok, tc.want)
			}
		})
	}
}

func TestSpecErrors(t *testing.T) {
	bad := []api.ScheduleSpec{{}, {Cron: "nope"}, {Cron: "* * * * *", Interval: api.Duration(time.Minute)}, {Interval: api.Duration(time.Millisecond)}, {Cron: "@daily", Timezone: "Mars/Base"}}
	now := time.Now()
	earlier := now.Add(-time.Second)
	bad = append(bad,
		api.ScheduleSpec{Cron: "0 0 31 2 *"},
		api.ScheduleSpec{Cron: "@hourly", StartAt: &now, EndAt: &earlier},
		api.ScheduleSpec{Interval: api.Duration(time.Minute), StartAt: &now, EndAt: &earlier},
	)
	for i, s := range bad {
		if _, err := compileSpec(s, time.Now()); err == nil {
			t.Errorf("case %d should fail", i)
		}
	}
	past := now.Add(-time.Hour)
	before := past.Add(-time.Hour)
	for i, s := range []api.ScheduleSpec{
		{Cron: "0 0 29 2 *"},
		{Cron: "@hourly", StartAt: &now, EndAt: &now},
		{Cron: "@hourly", StartAt: &before, EndAt: &past},
	} {
		if _, err := compileSpec(s, now); err != nil {
			t.Errorf("valid case %d: %v", i, err)
		}
	}
}

func TestJitterStable(t *testing.T) {
	c, _ := compileSpec(api.ScheduleSpec{Cron: "@hourly", Jitter: api.Duration(time.Minute)}, time.Now())
	n := time.Date(2026, 1, 1, 1, 0, 0, 0, time.UTC)
	a, b := c.jitterFor("s1", n), c.jitterFor("s1", n)
	if a != b || a < 0 || a >= time.Minute {
		t.Fatalf("jitter %v %v", a, b)
	}
}

func TestJitterKeepsFiresInOrder(t *testing.T) {
	anchor := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	c, err := compileSpec(api.ScheduleSpec{Interval: api.Duration(time.Second), Jitter: api.Duration(time.Hour)}, anchor)
	if err != nil {
		t.Fatal(err)
	}
	for i := range 100 {
		nominal := anchor.Add(time.Duration(i) * time.Second)
		if delay := c.jitterFor("billing", nominal); delay >= time.Second {
			t.Fatalf("fire crosses next occurrence: %v", delay)
		}
	}
}
