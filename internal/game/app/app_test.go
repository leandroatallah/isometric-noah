package gamesetup

import (
	"os"
	"testing"

	"github.com/boilerplate/ebiten-template/internal/engine/data/config"
	"github.com/boilerplate/ebiten-template/internal/engine/debug"
)

func TestMain(m *testing.M) {
	// Reset the global flag set between tests if needed
	// But since TestMain runs once, we just run the tests
	os.Exit(m.Run())
}

func TestNewConfig(t *testing.T) {
	// We need to reset flag.CommandLine before calling NewConfig if other tests call it
	// or if we call it multiple times in this test.
	// Since this is the only test calling it so far, it's fine.

	cfg := NewConfig()
	if cfg == nil {
		t.Fatal("NewConfig returned nil")
	}

	if cfg.ScreenWidth != ScreenWidth {
		t.Errorf("expected ScreenWidth %d, got %d", ScreenWidth, cfg.ScreenWidth)
	}

	if cfg.DefaultVolume != DefaultVolume {
		t.Errorf("expected DefaultVolume %f, got %f", DefaultVolume, cfg.DefaultVolume)
	}
	if cfg.IgnoreCollisions {
		t.Error("expected IgnoreCollisions false by default")
	}
}

func TestRegisterDebugFlags_IgnoreCollisions(t *testing.T) {
	oldCfg := *config.Get()
	t.Cleanup(func() {
		config.Set(&oldCfg)
		debug.Reset()
	})
	debug.Reset()
	config.Set(&config.AppConfig{})
	RegisterDebugFlags()

	for _, entry := range debug.List() {
		if entry.Name != "ignore_collisions" {
			continue
		}
		if entry.Ptr == nil {
			t.Fatal("ignore_collisions registry entry has nil pointer")
		}
		*entry.Ptr = true
		if !config.Get().IgnoreCollisions {
			t.Error("toggling ignore_collisions did not enable config flag")
		}
		*entry.Ptr = false
		if config.Get().IgnoreCollisions {
			t.Error("toggling ignore_collisions did not disable config flag")
		}
		return
	}
	t.Fatal("ignore_collisions not found in debug registry")
}

func TestGetPhases(t *testing.T) {
	phases := GetPhases()
	if len(phases) == 0 {
		t.Fatal("GetPhases returned empty slice")
	}

	// Basic check for phase 1
	if phases[0].ID != 1 {
		t.Errorf("expected phase 1 ID to be 1, got %d", phases[0].ID)
	}
}
