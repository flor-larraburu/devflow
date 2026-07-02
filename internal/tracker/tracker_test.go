package tracker

import (
	"testing"
	"time"
)

func newTestStore(t *testing.T) (*Store, *time.Time) {
	t.Helper()
	now := time.Date(2025, 1, 6, 9, 0, 0, 0, time.UTC) // lunes
	s := NewStore(t.TempDir())
	clock := now
	s.Now = func() time.Time { return clock }
	return s, &clock
}

func advance(clock *time.Time, d time.Duration) {
	*clock = clock.Add(d)
}

func TestStartPingStop(t *testing.T) {
	s, clock := newTestStore(t)
	if err := s.Start("feature/QMS-1-x", "QMS-1", "/r"); err != nil {
		t.Fatal(err)
	}
	advance(clock, 30*time.Minute)
	cur, err := s.CurrentState()
	if err != nil {
		t.Fatal(err)
	}
	if cur == nil || cur.JiraKey != "QMS-1" || cur.ElapsedSeconds != 1800 {
		t.Errorf("CurrentState: %+v", cur)
	}
	advance(clock, 15*time.Minute)
	res, err := s.Stop(60, 3600)
	if err != nil {
		t.Fatal(err)
	}
	if res == nil || res.Seconds != 45*60 || res.Skipped {
		t.Errorf("Stop result: %+v", res)
	}
	if cur2, _ := s.CurrentState(); cur2 != nil {
		t.Errorf("session should be cleared, got %+v", cur2)
	}
}

func TestSavePartialAccumulates(t *testing.T) {
	s, clock := newTestStore(t)
	_ = s.Start("b", "K-1", "/r")
	advance(clock, 20*time.Minute)
	if _, err := s.SavePartial("/r", 3600); err != nil {
		t.Fatal(err)
	}
	advance(clock, 10*time.Minute)
	res, _ := s.Stop(60, 3600)
	if res.Seconds != 30*60 {
		t.Errorf("expected 1800 secs, got %d", res.Seconds)
	}
}

func TestSavePartialIgnoresOtherRepo(t *testing.T) {
	s, clock := newTestStore(t)
	_ = s.Start("b", "K-1", "/r")
	advance(clock, 10*time.Minute)
	res, err := s.SavePartial("/other", 3600)
	if err != nil {
		t.Fatal(err)
	}
	if res != nil {
		t.Errorf("should ignore other repo, got %+v", res)
	}
}

func TestIdleGapDiscarded(t *testing.T) {
	s, clock := newTestStore(t)
	_ = s.Start("b", "K-1", "/r")
	// Trabaja 25 min y queda registrado el latido.
	advance(clock, 25*time.Minute)
	_ = s.Ping()
	// Se va: 2h sin actividad. Umbral 60 min → se descartan 60 min.
	advance(clock, 2*time.Hour)
	res, _ := s.Stop(60, 3600)
	// uncommitted = 25min + 2h = 8700s. since_active = 7200s.
	// since_active - threshold = 7200 - 3600 = 3600 descartados.
	// billable uncommitted = 8700 - 3600 = 5100s.
	if res.Discarded != 3600 {
		t.Errorf("discarded: %d (want 3600)", res.Discarded)
	}
	if res.Seconds != 5100 {
		t.Errorf("seconds: %d (want 5100)", res.Seconds)
	}
}

func TestPauseResume(t *testing.T) {
	s, clock := newTestStore(t)
	_ = s.Start("b", "K-1", "/r")
	advance(clock, 30*time.Minute)
	pr, err := s.Pause()
	if err != nil {
		t.Fatal(err)
	}
	if pr == nil || pr.AccumulatedSeconds != 1800 {
		t.Errorf("pause: %+v", pr)
	}
	// Pasa 5h pausado: no debe contar.
	advance(clock, 5*time.Hour)
	cur, _ := s.CurrentState()
	if cur == nil || !cur.Paused || cur.ElapsedSeconds != 1800 {
		t.Errorf("paused current: %+v", cur)
	}
	rr, err := s.Resume()
	if err != nil {
		t.Fatal(err)
	}
	if rr == nil || rr.PartialSeconds != 1800 {
		t.Errorf("resume: %+v", rr)
	}
	advance(clock, 10*time.Minute)
	res, _ := s.Stop(60, 3600)
	if res.Seconds != 40*60 {
		t.Errorf("expected 2400, got %d", res.Seconds)
	}
}

func TestStopBelowMinimum(t *testing.T) {
	s, clock := newTestStore(t)
	_ = s.Start("b", "K-1", "/r")
	advance(clock, 30*time.Second)
	res, _ := s.Stop(60, 3600)
	if res == nil || !res.Skipped || res.Seconds != 30 {
		t.Errorf("Stop below min: %+v", res)
	}
}

func TestSummaries(t *testing.T) {
	s, clock := newTestStore(t)
	// Sesión 1: 30 min QMS-1
	_ = s.Start("b1", "QMS-1", "/r")
	advance(clock, 30*time.Minute)
	_, _ = s.Stop(60, 3600)
	// Sesión 2: 45 min QMS-2
	_ = s.Start("b2", "QMS-2", "/r")
	advance(clock, 45*time.Minute)
	_, _ = s.Stop(60, 3600)
	// Sesión activa: 10 min QMS-1
	_ = s.Start("b1", "QMS-1", "/r")
	advance(clock, 10*time.Minute)

	today, _ := s.TodaySummary()
	if today["QMS-1"] != 30*60+10*60 || today["QMS-2"] != 45*60 {
		t.Errorf("today: %+v", today)
	}
	weekly, _ := s.WeeklySummary()
	if weekly["QMS-1"] != today["QMS-1"] || weekly["QMS-2"] != today["QMS-2"] {
		t.Errorf("weekly differs: %+v vs %+v", weekly, today)
	}
	if total := s.BranchTotalSeconds("QMS-1"); total != today["QMS-1"] {
		t.Errorf("branch total QMS-1: %d", total)
	}
}

func TestPendingRoundtrip(t *testing.T) {
	s, _ := newTestStore(t)
	if p := s.LoadPending(); len(p) != 0 {
		t.Errorf("expected empty, got %v", p)
	}
	if err := s.AppendPending(PendingEntry{Type: "worklog", Task: "X-1", Seconds: 600, Started: "2025-01-06T09:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	if err := s.AppendPending(PendingEntry{Type: "worklog", Task: "X-2", Seconds: 60, Started: "2025-01-06T10:00:00Z"}); err != nil {
		t.Fatal(err)
	}
	got := s.LoadPending()
	if len(got) != 2 || got[0].Task != "X-1" || got[1].Seconds != 60 {
		t.Errorf("pending: %+v", got)
	}
	if got[0].SavedAt == "" {
		t.Errorf("SavedAt should be auto-set")
	}
	if err := s.WritePending(nil); err != nil {
		t.Fatal(err)
	}
	if p := s.LoadPending(); len(p) != 0 {
		t.Errorf("after WritePending(nil): %v", p)
	}
}

func TestStopNoSession(t *testing.T) {
	s, _ := newTestStore(t)
	res, err := s.Stop(60, 3600)
	if err != nil || res != nil {
		t.Errorf("Stop with no session: res=%+v err=%v", res, err)
	}
	pr, _ := s.Pause()
	if pr != nil {
		t.Errorf("Pause with no session: %+v", pr)
	}
	rr, _ := s.Resume()
	if rr != nil {
		t.Errorf("Resume with no session: %+v", rr)
	}
}
