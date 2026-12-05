package jobs

import (
	"context"
	"errors"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/meckpomboy/wp-plattform/internal/store"
)

func newQueue(t *testing.T) *Queue {
	t.Helper()
	st, err := store.Open(filepath.Join(t.TempDir(), "panel.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { st.Close() })
	return New(st)
}

func runNext(t *testing.T, q *Queue) {
	t.Helper()
	if ran, err := q.next(context.Background()); !ran || err != nil {
		t.Fatalf("next: %v %v", ran, err)
	}
}

func TestJobsRunInOrderAndRecordResult(t *testing.T) {
	q, ctx := newQueue(t), context.Background()
	step := func(err error) Func {
		return func(ctx context.Context, r *Run) error {
			return r.Step(ctx, "Schritt", time.Second, func(context.Context) error { return err })
		}
	}
	q.Register("ok", "Gut", step(nil))
	q.Register("bad", "Schlecht", step(errors.New("kaputt\x1b[31m\nzweite Zeile")))
	q.Register("panic", "Absturz", func(context.Context, *Run) error { panic("boom") })

	var ids []int64
	for _, k := range []string{"ok", "bad", "panic"} {
		id, err := q.Enqueue(ctx, k, nil)
		if err != nil {
			t.Fatal(err)
		}
		ids = append(ids, id)
	}
	if n, _ := q.Ahead(ctx, ids[2]); n != 2 {
		t.Fatalf("ahead: %d", n)
	}
	for range ids {
		runNext(t, q)
	}
	want := []struct{ status, log string }{
		{Done, "✓ Schritt\n"},
		{Failed, "✗ Fehler: Schritt: kaputt[31m zweite Zeile\n"},
		{Failed, "✗ Fehler: interner Fehler"},
	}
	for i, id := range ids {
		j, err := q.Get(ctx, id)
		if err != nil || j.Status != want[i].status || !strings.HasPrefix(j.Log, want[i].log) || j.Finished.IsZero() {
			t.Fatalf("job %d: %+v %v", id, j, err)
		}
	}
	if _, err := q.Enqueue(ctx, "missing", nil); err == nil {
		t.Fatal("unknown kind accepted")
	}
}

func TestStepTimeout(t *testing.T) {
	q, ctx := newQueue(t), context.Background()
	q.Register("slow", "Langsam", func(ctx context.Context, r *Run) error {
		return r.Step(ctx, "Warten", time.Millisecond, func(ctx context.Context) error {
			<-ctx.Done()
			return ctx.Err()
		})
	})
	id, _ := q.Enqueue(ctx, "slow", nil)
	runNext(t, q)
	if j, _ := q.Get(ctx, id); j.Status != Failed {
		t.Fatalf("status %s", j.Status)
	}
}

func TestRecover(t *testing.T) {
	q, ctx := newQueue(t), context.Background()
	q.Register("x", "X", func(context.Context, *Run) error { return nil })
	id, _ := q.Enqueue(ctx, "x", nil)
	if _, err := q.db.Exec("UPDATE jobs SET status = ?", Running); err != nil {
		t.Fatal(err)
	}
	if err := q.Recover(ctx); err != nil {
		t.Fatal(err)
	}
	if j, _ := q.Get(ctx, id); j.Status != Failed {
		t.Fatalf("status %s", j.Status)
	}
}

func TestDailySchedule(t *testing.T) {
	q, ctx := newQueue(t), context.Background()
	q.Register("m", "M", func(context.Context, *Run) error { return nil })
	now := time.Date(2027, 3, 1, 2, 0, 0, 0, time.UTC)
	q.Now = func() time.Time { return now }
	count := func() int {
		list, err := q.List(ctx, 100)
		if err != nil {
			t.Fatal(err)
		}
		return len(list)
	}
	check := func(want int) {
		t.Helper()
		if err := q.due(ctx, Daily{Kind: "m", Hour: 3}); err != nil {
			t.Fatal(err)
		}
		if got := count(); got != want {
			t.Fatalf("at %v: %d jobs, want %d", now, got, want)
		}
		for {
			if ran, err := q.next(ctx); err != nil {
				t.Fatal(err)
			} else if !ran {
				return
			}
		}
	}
	check(1) // catches up yesterday's slot
	check(1)
	now = now.Add(59 * time.Minute)
	check(1)
	now = now.Add(time.Minute)
	check(2) // 03:00
	now = now.Add(time.Hour)
	check(2)
	now = now.AddDate(0, 0, 3)
	check(3) // several missed days, one run
}
