package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {
	solution := []int{}
	longest := l1
	shortest := l2
	if len(l1) > len(l2) {
		longest = l1
		shortest = l2
	}
	if len(l1) < len(l2) {
		longest = l2
		shortest = l1
	}

	for i := range shortest {
		if longest[i] > shortest[i] {
			solution = append(solution, longest[i])
		}
		if shortest[i] >= longest[i] {
			solution = append(solution, shortest[i])
		}
	}
	if len(l1) != len(l2) {
		for i := len(shortest); i >= len(longest); i++ {
			solution = append(solution, longest...)
		}
	}
	return solution
}
