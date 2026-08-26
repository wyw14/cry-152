package api

import (
	"context"
	"time"
)

func (s *Server) StatusWithDeadline(parent context.Context, timeout time.Duration) (string, error) {
	ctx, cancel := context.WithTimeout(parent, timeout)
	defer cancel()
	select {
	case <-ctx.Done():
		return "", ctx.Err()
	default:
		return s.StatusText(), nil
	}
}
