package persistence

import "testing"

func TestAncestorNodesNearestFirstAndLimitedToThree(t *testing.T) {
	nodes := ancestorNodes("1/4/7/9/12", 12)
	if len(nodes) != 3 {
		t.Fatalf("len=%d", len(nodes))
	}
	wantIDs := []int64{9, 7, 4}
	for i, want := range wantIDs {
		if nodes[i].UserID != want || nodes[i].Level != i+1 {
			t.Fatalf("node[%d]=%+v, want user=%d level=%d", i, nodes[i], want, i+1)
		}
	}
}

func TestAncestorNodesKeepsLastPartWhenItIsNotCurrentUser(t *testing.T) {
	nodes := ancestorNodes("1/4", 9)
	if len(nodes) != 2 || nodes[0].UserID != 4 || nodes[1].UserID != 1 {
		t.Fatalf("nodes=%+v", nodes)
	}
}
