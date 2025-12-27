package dset

type Set struct {
	parent []int
}

func NewSet(n int) *Set {
	s := &Set{parent: make([]int, n)}

	for i := 0; i < n; i++ {
		s.parent[i] = i
	}
	return s
}

func (s *Set) FindRepresentative(x int) int {
	root := x
	for s.parent[root] != root {
		root = s.parent[root]
	}

	// Path compression (iterative)
	for s.parent[x] != root {
		next := s.parent[x]
		s.parent[x] = root
		x = next
	}

	return root
}

func (s *Set) AreIndependent(x, y int) bool {
	return s.FindRepresentative(x) != s.FindRepresentative(y)
}

func (s *Set) Join(x, y int) {
	rootX := s.FindRepresentative(x)
	rootY := s.FindRepresentative(y)

	if rootX != rootY {
		s.parent[rootY] = rootX
	}
}
