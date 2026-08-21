package fundingaudit

type Coordinator struct{ ledger *Ledger }

func NewCoordinator(values []Grant) *Coordinator {
	return &Coordinator{ledger: NewLedger(values, SnapshotPolicy{Mode: "fast", CacheReads: true})}
}
func (c *Coordinator) Snapshot() []*Grant { return c.ledger.Snapshot() }
func (c *Coordinator) Record(value Grant) { c.ledger.Append(value) }
