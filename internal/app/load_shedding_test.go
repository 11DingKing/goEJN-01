package app

import "testing"

// TestOffGridLoadSheddingIsPersistedForEveryLoad checks the load-shedding
// outcome that a dispatcher observes after requesting a grid connection while
// the microgrid is still running off-grid: every non-priority-1 load must be
// shed in the stored fleet, not only in the response payload, and every
// priority-1 load must stay energized.
func TestOffGridLoadSheddingIsPersistedForEveryLoad(t *testing.T) {
	svc, _ := testService(t)

	bs, err := svc.InitiateBlackStart("dispatcher-chen")
	if err != nil {
		t.Fatalf("initiate black start: %v", err)
	}
	if _, err := svc.StartBlackStart(bs.ID); err != nil {
		t.Fatalf("start black start: %v", err)
	}
	if _, err := svc.RestoreBus(bs.ID); err != nil {
		t.Fatalf("restore bus: %v", err)
	}

	_, reported, err := svc.RequestGridConnection(bs.ID)
	if err != nil {
		t.Fatalf("request grid connection: %v", err)
	}

	reportedShed := 0
	for _, l := range reported {
		if l.Shed {
			reportedShed++
		}
	}
	if reportedShed != 4 {
		t.Fatalf("response reported %d shed loads, want 4", reportedShed)
	}

	var stillEnergized []string
	for _, l := range svc.ListLoads() {
		if l.Priority == 1 {
			if !l.Energized || l.Shed {
				t.Errorf("priority-1 load %s (%s) must stay energized, got energized=%v shed=%v",
					l.ID, l.Name, l.Energized, l.Shed)
			}
			continue
		}
		if l.Energized || !l.Shed {
			stillEnergized = append(stillEnergized, l.ID)
		}
	}
	if len(stillEnergized) != 0 {
		t.Errorf("stored fleet still reports non-priority-1 loads as energized: %v (want none)", stillEnergized)
	}
}
