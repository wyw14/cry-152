package cue

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/model"
)

// cueLine serializes a well-formed cue as a single NDJSON line.
func cueLine(name string) string {
	cue := model.Cue{
		ID:         uuid.New(),
		Name:       name,
		Motions:    []model.Motion{model.NewMotion("hoist-1", 4, 2)},
		Generation: 1,
	}
	b, _ := json.Marshal(cue)
	return string(b) + "\n"
}

// TestLoadSurfacesBufferOverflow reproduces the reported bug. When a cue line
// exceeds the scanner's effective capacity (max(MaxBytes, 4096) because Load
// seeds the buffer with make([]byte, 4096)), the scanner stops with
// bufio.ErrTooLong. Before the fix Load returned the partial queue with a nil
// error — the "silent half-queue publish" that made scenes disappear after a
// large cue with no parse error. After the fix Load must surface the error and
// return no cues.
func TestLoadSurfacesBufferOverflow(t *testing.T) {
	// MaxBytes == 4096 means no allocation beyond the seeded buffer, so the
	// effective token limit is 4096 bytes. A cue line padded past that forces
	// bufio.ErrTooLong.
	loader := Loader{MaxBytes: 4096}

	var sb strings.Builder
	sb.WriteString(cueLine("small"))
	sb.WriteString(cueLine("huge"))
	// Pad the second line's trailing region past the 4096-byte capacity.
	sb.WriteString(strings.Repeat(" ", 4096))

	out, err := loader.Load([]byte(sb.String()))
	if err == nil {
		t.Fatalf("expected a buffer-overflow error, got nil (silent half-queue of %d cues)", len(out))
	}
	if !strings.Contains(err.Error(), "too long") {
		t.Fatalf("expected bufio.ErrTooLong, got: %v", err)
	}
	if len(out) != 0 {
		t.Fatalf("expected no partial cues on error, got %d", len(out))
	}
}

// TestLoadHappyPath ensures normal input still loads every cue.
func TestLoadHappyPath(t *testing.T) {
	loader := Loader{MaxBytes: 1 << 20}
	var sb strings.Builder
	for _, name := range []string{"a", "b", "c"} {
		sb.WriteString(cueLine(name))
	}
	out, err := loader.Load([]byte(sb.String()))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(out) != 3 {
		t.Fatalf("expected 3 cues, got %d", len(out))
	}
}

// TestLoadRejectsBadJSON ensures a genuine parse error is still reported (so
// the capacity fix did not mask real unmarshal failures).
func TestLoadRejectsBadJSON(t *testing.T) {
	loader := Loader{MaxBytes: 1 << 20}
	_, err := loader.Load([]byte("{not json}\n"))
	if err == nil {
		t.Fatal("expected a parse error for malformed input, got nil")
	}
}
