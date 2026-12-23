package effort_test

import (
	"errors"
	"testing"

	"github.com/weka/ldd-evals/runner/internal/effort"
)

func TestParse_Success(t *testing.T) {
	t.Parallel()
	for name, want := range map[string]effort.Level{
		"low": effort.Low, "medium": effort.Medium, "high": effort.High, "xhigh": effort.XHigh, "max": effort.Max,
		" high ": effort.High, "": "",
	} {
		got, err := effort.Parse(name)
		if err != nil || got != want {
			t.Errorf("Parse(%q) = %q, %v, want %q", name, got, err, want)
		}
	}
}

func TestParse_Error(t *testing.T) {
	t.Parallel()
	for _, name := range []string{"auto", "ultracode", "HIGH", "3"} {
		if _, err := effort.Parse(name); !errors.Is(err, effort.ErrUnknownLevel) {
			t.Errorf("Parse(%q) error = %v, want ErrUnknownLevel", name, err)
		}
	}
}
