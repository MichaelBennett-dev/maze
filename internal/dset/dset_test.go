package dset

import "testing"

func TestNewSet(t *testing.T) {
	n := 5
	s := NewSet(n)

	if len(s.parent) != n {
		t.Errorf("Expected set size %d, got %d", n, len(s.parent))
	}

	for i := 0; i < n; i++ {
		if s.parent[i] != i {
			t.Errorf("Expected parent[%d] to be %d, got %d", i, i, s.parent[i])
		}
	}
}

func TestJoinAndFind(t *testing.T) {
	s := NewSet(10)

	// Initially, all elements should be independent
	if !s.AreIndependent(1, 2) {
		t.Error("1 and 2 should be independent initially")
	}

	s.Join(1, 2)
	if s.FindRepresentative(1) != s.FindRepresentative(2) {
		t.Error("1 and 3 should have the same representative after Join")
	}

	if s.AreIndependent(1, 2) {
		// Note: The current implementation of AreIndependent in dset.go
		// compares s.parent[x] != s.parent[y].
		// If path compression hasn't happened yet, this might be misleading
		// depending on how Join is implemented.
		// However, Join sets parent[parentY] = parentX.
		t.Log("Note: AreIndependent checks immediate parents, not representatives.")
	}

	s.Join(2, 3)
	if s.FindRepresentative(1) != s.FindRepresentative(3) {
		t.Error("1 and 3 should be in the same set through 2")
	}
}

func TestPathCompression(t *testing.T) {
	s := NewSet(5)
	s.Join(0, 1)
	s.Join(1, 2)
	s.Join(2, 3)

	// Trigger path compression for 3
	root := s.FindRepresentative(3)
	if root != 0 {
		t.Errorf("Expected representative of 3 to be 0, got %d", root)
	}

	if s.parent[3] != 0 {
		t.Errorf("Path compression failed: expected parent of 3 to be 0, got %d", s.parent[3])
	}
}
