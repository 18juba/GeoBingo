package engine

import "testing"

func FuzzDistinctAssignment(f *testing.F) {
	f.Add([]byte{3, 3, 3, 12, 24, 48})
	f.Add([]byte{1, 1, 1})
	f.Add([]byte{1, 2, 4, 8, 16, 32})
	f.Fuzz(func(t *testing.T, data []byte) {
		if len(data) > 6 {
			data = data[:6]
		}
		cells := make([][]string, len(data))
		for i, mask := range data {
			for bit := 0; bit < 6; bit++ {
				if mask&(1<<bit) != 0 {
					cells[i] = append(cells[i], string(rune('a'+bit)))
				}
			}
		}
		used := map[string]bool{}
		var brute func(int) bool
		brute = func(i int) bool {
			if i == len(cells) {
				return true
			}
			for _, id := range cells[i] {
				if used[id] {
					continue
				}
				used[id] = true
				if brute(i + 1) {
					return true
				}
				delete(used, id)
			}
			return false
		}
		if DistinctAssignment(cells) != brute(0) {
			t.Fatal("matching disagrees with exhaustive search", cells)
		}
	})
}
