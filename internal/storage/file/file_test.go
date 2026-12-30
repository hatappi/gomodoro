package file_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/flock"

	"github.com/hatappi/gomodoro/internal/config"
	"github.com/hatappi/gomodoro/internal/domain"
	"github.com/hatappi/gomodoro/internal/storage/file"
)

func TestFileStorage_IgnoresLockFilesLeftByCrash(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	for _, name := range []string{"gomodoro.lock", "storage.lock"} {
		if err := os.WriteFile(filepath.Join(dir, name), []byte("99999"), 0o600); err != nil {
			t.Fatal(err)
		}
	}

	s := file.NewFileStorage(config.StorageConfig{Dir: dir})
	if err := s.SaveTask(&domain.Task{ID: "1", Title: "task"}); err != nil {
		t.Errorf("SaveTask: %v", err)
	}
}

func TestFileStorage_FailsWhileLockIsHeld(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()

	other := flock.New(filepath.Join(dir, "storage.lock"))
	if err := other.Lock(); err != nil {
		t.Fatal(err)
	}

	s := file.NewFileStorage(config.StorageConfig{Dir: dir})
	if _, err := s.GetTasks(); err == nil {
		t.Error("GetTasks succeeded while another holder had the lock")
	}

	if err := other.Unlock(); err != nil {
		t.Fatal(err)
	}

	if _, err := s.GetTasks(); err != nil {
		t.Errorf("GetTasks after release: %v", err)
	}
}

func TestFileStorage_PomodoroLifecycle(t *testing.T) {
	t.Parallel()

	s := file.NewFileStorage(config.StorageConfig{Dir: t.TempDir()})

	if got, err := s.GetLatestPomodoro(); got != nil || err != nil {
		t.Fatalf("GetLatestPomodoro on empty storage = %v, %v", got, err)
	}

	if _, err := s.UpdatePomodoroState("1", domain.PomodoroStatePaused, 0, 0); err == nil {
		t.Error("UpdatePomodoroState succeeded without a pomodoro")
	}

	if err := s.SavePomodoro(&domain.Pomodoro{ID: "1", State: domain.PomodoroStateActive}); err != nil {
		t.Fatal(err)
	}

	for state, active := range map[domain.PomodoroState]bool{
		domain.PomodoroStateActive:   true,
		domain.PomodoroStatePaused:   true,
		domain.PomodoroStateFinished: false,
	} {
		if _, err := s.UpdatePomodoroState("1", state, 1, 2); err != nil {
			t.Fatal(err)
		}

		if got, err := s.GetActivePomodoro(); err != nil || (got != nil) != active {
			t.Errorf("GetActivePomodoro in state %s = %v, %v", state, got, err)
		}
	}

	if err := s.DeletePomodoro("other"); err != nil {
		t.Fatal(err)
	}

	if got, err := s.GetLatestPomodoro(); got == nil || err != nil {
		t.Fatalf("pomodoro was deleted by another ID: %v, %v", got, err)
	}

	if err := s.DeletePomodoro("1"); err != nil {
		t.Fatal(err)
	}

	if got, err := s.GetLatestPomodoro(); got != nil || err != nil {
		t.Errorf("GetLatestPomodoro after delete = %v, %v", got, err)
	}
}

func TestFileStorage_TaskLifecycle(t *testing.T) {
	t.Parallel()

	s := file.NewFileStorage(config.StorageConfig{Dir: t.TempDir()})

	for _, id := range []string{"1", "2"} {
		if err := s.SaveTask(&domain.Task{ID: id, Title: "task " + id}); err != nil {
			t.Fatal(err)
		}
	}

	if err := s.UpdateTask(&domain.Task{ID: "2", Title: "renamed"}); err != nil {
		t.Fatal(err)
	}

	if err := s.DeleteTask("1"); err != nil {
		t.Fatal(err)
	}

	tasks, err := s.GetTasks()
	if err != nil {
		t.Fatal(err)
	}

	if len(tasks) != 1 || tasks[0].ID != "2" || tasks[0].Title != "renamed" {
		t.Errorf("tasks = %+v, want only the renamed task 2", tasks)
	}
}
