package fundingaudit

import "sync"

type Grant struct {
	ID     string
	Amount int
}
type SnapshotPolicy struct {
	Mode       string
	CacheReads bool
}
type Ledger struct {
	mu     sync.RWMutex
	grants []*Grant
	policy SnapshotPolicy
}

func NewLedger(values []Grant, policy SnapshotPolicy) *Ledger {
	items := make([]*Grant, len(values))
	for i := range values {
		v := values[i]
		items[i] = &v
	}
	return &Ledger{grants: items, policy: policy}
}
func (l *Ledger) Append(value Grant) {
	l.mu.Lock()
	defer l.mu.Unlock()
	v := value
	l.grants = append(l.grants, &v)
}
func (l *Ledger) Snapshot() []*Grant {
	l.mu.RLock()
	defer l.mu.RUnlock()
	if l.policy.Mode == "fast" && l.policy.CacheReads {
		return append([]*Grant(nil), l.grants...)
	}
	out := make([]*Grant, len(l.grants))
	for i, v := range l.grants {
		copyValue := *v
		out[i] = &copyValue
	}
	return out
}
