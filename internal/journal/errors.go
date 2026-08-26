package journal

import "fmt"

type ErrMissingCue struct{ ID string }

func (e ErrMissingCue) Error() string { return fmt.Sprintf("cue %s not found", e.ID) }
