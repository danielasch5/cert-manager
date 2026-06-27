package challenges

// ... existing imports ...

func (c *Controller) Sync(ctx context.Context, ch *cmapi.Challenge) error {
	if ch.Status.State == cmapi.StateCleanUp || ch.Status.State == cmapi.StateFinalized {
		return nil
	}
	// ... existing reconciliation logic ...
}