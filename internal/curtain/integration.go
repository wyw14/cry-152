package curtain

import (
	"context"
	"github.com/google/uuid"
	"github.com/wyw14/cry-152/internal/journal"
	"github.com/wyw14/cry-152/internal/model"
)

func (c *Controller) SetPosition(ctx context.Context, session model.Session, position float64, store *journal.Store) error {
	if err := c.Move(ctx, position); err != nil {
		return err
	}
	return store.Append(journal.Event{ID: uuid.New(), Kind: "curtain", Message: "curtain moved", SessionID: session.ID})
}

func (c *Controller) AttachJournal(store *journal.Store, session model.Session) {
	_ = store.Append(journal.Event{ID: uuid.New(), Kind: "curtain", Message: "curtain attached", SessionID: session.ID})
}
