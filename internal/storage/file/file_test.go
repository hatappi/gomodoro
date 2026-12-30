package file_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/gofrs/flock"

	"github.com/hatappi/gomodoro/internal/config"
	"github.com/hatappi/gomodoro/internal/storage"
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
	if err := s.SaveTask(&storage.Task{ID: "1", Title: "task"}); err != nil {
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
