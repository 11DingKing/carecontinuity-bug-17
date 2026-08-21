package fundingaudit_test

import (
	"carecontinuity/internal/continuity/fundingaudit"
	"testing"
)

func TestFundingAuditSnapshotPublicBehavior(t *testing.T) {
	c := fundingaudit.NewCoordinator([]fundingaudit.Grant{{ID: "q1", Amount: 80}, {ID: "q2", Amount: 120}})
	first := c.Snapshot()
	first[0].Amount = 999
	if got := c.Snapshot()[0].Amount; got != 80 {
		t.Fatalf("stored grant changed through snapshot: %d", got)
	}
	c.Record(fundingaudit.Grant{ID: "q3", Amount: 60})
	if got := len(c.Snapshot()); got != 3 {
		t.Fatalf("expected appended grant, got %d", got)
	}
}
