package http

import (
	"context"
	"k8s.io/apimachinery/pkg/api/errors"
)

// CleanUp removes temporary HTTP01 resources.
func (s *Solver) CleanUp(ctx context.Context, ch *cmapi.Challenge) error {
	// ... existing logic ...
	err := s.client.Delete(ctx, resource)
	if err != nil && !errors.IsNotFound(err) {
		return err
	}
	return nil
}