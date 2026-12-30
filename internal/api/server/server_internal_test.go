package server

import (
	"context"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gorilla/websocket"

	"github.com/hatappi/gomodoro/internal/client/graphql"
	gqlgen "github.com/hatappi/gomodoro/internal/client/graphql/generated"
	"github.com/hatappi/gomodoro/internal/config"
	"github.com/hatappi/gomodoro/internal/core"
	"github.com/hatappi/gomodoro/internal/core/event"
	"github.com/hatappi/gomodoro/internal/storage/file"
)

func newTestServer(t *testing.T) *httptest.Server {
	t.Helper()

	storage := file.NewFileStorage(config.StorageConfig{Dir: t.TempDir()})
	bus := event.NewInMemoryBus()
	pomodoroService := core.NewPomodoroService(storage, bus, config.DefaultBreakFrequency)
	s := NewServer(config.APIConfig{}, pomodoroService, core.NewTaskService(storage, bus), bus)

	ts := httptest.NewServer(s.router)
	t.Cleanup(ts.Close)

	return ts
}

func TestServer_WebSocketOrigin(t *testing.T) {
	t.Parallel()

	ts := newTestServer(t)

	tests := map[string]struct {
		origin string
		want   int
	}{
		"no origin":    {origin: "", want: http.StatusSwitchingProtocols},
		"same origin":  {origin: ts.URL, want: http.StatusSwitchingProtocols},
		"other origin": {origin: "https://example.com", want: http.StatusForbidden},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			t.Parallel()

			header := http.Header{}
			if tt.origin != "" {
				header.Set("Origin", tt.origin)
			}

			dialer := websocket.Dialer{Subprotocols: []string{"graphql-transport-ws"}}

			conn, res, err := dialer.Dial("ws"+strings.TrimPrefix(ts.URL, "http")+"/graphql/query", header)
			if conn != nil {
				defer func() { _ = conn.Close() }()
			}

			if res == nil {
				t.Fatalf("no response: %v", err)
			}

			defer func() { _ = res.Body.Close() }()

			if res.StatusCode != tt.want {
				t.Errorf("status = %d, want %d", res.StatusCode, tt.want)
			}
		})
	}
}

func TestServer_UpdateTaskWithoutTitleKeepsTitle(t *testing.T) {
	t.Parallel()

	ts := newTestServer(t)
	client := newTestClient(ts)

	task, err := client.CreateTask(context.Background(), "title")
	if err != nil {
		t.Fatal(err)
	}

	body := strings.NewReader(`{"query":"mutation { updateTask(input: {id: \"` + task.ID + `\"}) { id } }"}`)

	req, err := http.NewRequestWithContext(context.Background(), http.MethodPost, ts.URL+"/graphql/query", body)
	if err != nil {
		t.Fatal(err)
	}

	req.Header.Set("Content-Type", "application/json")

	res, err := http.DefaultClient.Do(req)
	if err != nil {
		t.Fatal(err)
	}

	defer func() { _ = res.Body.Close() }()

	if res.StatusCode != http.StatusOK {
		t.Errorf("status = %d, want %d", res.StatusCode, http.StatusOK)
	}

	got, err := client.GetTask(context.Background(), task.ID)
	if err != nil {
		t.Fatal(err)
	}

	if got.Title != "title" {
		t.Errorf("title = %q, want %q", got.Title, "title")
	}
}

func TestRunner_EnsureRunningUsesIdleServer(t *testing.T) {
	t.Parallel()

	var lc net.ListenConfig

	ln, err := lc.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}

	addr := ln.Addr().String()
	if err := ln.Close(); err != nil {
		t.Fatal(err)
	}

	cfg := config.DefaultConfig()
	cfg.API.Addr = addr
	cfg.Storage.Dir = t.TempDir()

	running := NewRunner(cfg)
	if err := running.Start(context.Background()); err != nil {
		t.Fatal(err)
	}

	t.Cleanup(func() { _ = running.Stop(context.Background()) })

	if err := NewRunner(cfg).EnsureRunning(context.Background()); err != nil {
		t.Errorf("EnsureRunning: %v", err)
	}
}

type fakeTimeEntryPoster struct {
	start    time.Time
	duration int
}

func (f *fakeTimeEntryPoster) PostTimeEntry(_ context.Context, _ string, start time.Time, duration int) error {
	f.start = start
	f.duration = duration

	return nil
}

func TestWithRecordToggl_StartsEntryBeforeElapsedTime(t *testing.T) {
	t.Parallel()

	poster := &fakeTimeEntryPoster{}
	s := &Server{}
	WithRecordToggl(poster)(s)

	const elapsed = 25 * time.Minute

	before := time.Now()

	if err := s.completeFuncs[0](context.Background(), "task", true, elapsed); err != nil {
		t.Fatal(err)
	}

	after := time.Now()

	if poster.start.Before(before.Add(-elapsed)) || poster.start.After(after.Add(-elapsed)) {
		t.Errorf("start = %s, want %s before now", poster.start, elapsed)
	}

	if poster.duration != int(elapsed.Seconds()) {
		t.Errorf("duration = %d, want %d", poster.duration, int(elapsed.Seconds()))
	}
}

func newTestClient(ts *httptest.Server) *graphql.ClientWrapper {
	return graphql.NewClientWrapper(config.APIConfig{Addr: strings.TrimPrefix(ts.URL, "http://")})
}

func TestServer_CurrentPomodoroIsNullWithoutSession(t *testing.T) {
	t.Parallel()

	pomodoro, err := newTestClient(newTestServer(t)).GetCurrentPomodoro(context.Background())
	if pomodoro != nil || err != nil {
		t.Errorf("GetCurrentPomodoro = %+v, %v, want nil, nil", pomodoro, err)
	}
}

func TestServer_ResetIsPublishedToSubscribers(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	client := newTestClient(newTestServer(t))

	if _, err := client.ConnectSubscription(ctx); err != nil {
		t.Fatal(err)
	}

	defer func() { _ = client.DisconnectSubscription() }()

	events, errs, _, err := client.SubscribeToEvents(ctx, gqlgen.EventReceivedInput{
		EventCategory: []gqlgen.EventCategory{gqlgen.EventCategoryPomodoro},
	})
	if err != nil {
		t.Fatal(err)
	}

	// The subscription starts asynchronously, so repeat until an event arrives.
	ticker := time.NewTicker(50 * time.Millisecond)
	defer ticker.Stop()

	for {
		select {
		case e := <-events:
			if e.GetEventType() == event.PomodoroReset {
				return
			}
		case err := <-errs:
			t.Fatalf("subscription failed: %v", err)
		case <-ctx.Done():
			t.Fatal("timed out waiting for the reset event")
		case <-ticker.C:
			input := gqlgen.StartPomodoroInput{
				WorkDurationSec: 60, BreakDurationSec: 60, LongBreakDurationSec: 60, TaskId: "task",
			}
			if _, err := client.StartPomodoro(ctx, input); err != nil {
				t.Fatal(err)
			}

			if _, err := client.ResetPomodoro(ctx); err != nil {
				t.Fatal(err)
			}
		}
	}
}
