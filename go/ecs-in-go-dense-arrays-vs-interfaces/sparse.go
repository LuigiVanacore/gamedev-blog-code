package ecsbench

// SparseSet finds the place of an entity in the dense arrays with two plain slices, no hashing.
type SparseSet struct {
	sparse []int32  // entity ID -> dense index, -1 when absent
	dense  []uint32 // dense index -> entity ID
}

func (s *SparseSet) Index(id uint32) (int, bool) {
	if int(id) >= len(s.sparse) || s.sparse[id] < 0 {
		return 0, false
	}
	return int(s.sparse[id]), true
}

// Add gives id the next free place at the end and returns it.
func (s *SparseSet) Add(id uint32) int {
	if i, ok := s.Index(id); ok {
		return i
	}
	for int(id) >= len(s.sparse) { // an ID we have never seen: make room
		s.sparse = append(s.sparse, -1)
	}
	s.sparse[id] = int32(len(s.dense))
	s.dense = append(s.dense, id)
	return len(s.dense) - 1
}

// Remove takes id out and returns the place it had. The last entity now owns
// that place, so the caller must move the data of the last entity there too.
func (s *SparseSet) Remove(id uint32) (int, bool) {
	i, ok := s.Index(id)
	if !ok {
		return 0, false
	}
	moved := s.dense[len(s.dense)-1]
	s.dense = swapRemove(s.dense, i)
	s.sparse[moved] = int32(i)
	s.sparse[id] = -1 // last, so that it is right also when id was the last one
	return i, true
}

// swapRemove puts the last value in place i and shortens the slice by one.
func swapRemove[T any](values []T, i int) []T {
	last := len(values) - 1
	values[i] = values[last]
	return values[:last]
}
