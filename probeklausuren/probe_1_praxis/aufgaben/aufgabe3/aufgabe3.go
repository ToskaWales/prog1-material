package aufgabe3

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// LongestOddRun erwartet eine Liste von Zahlen und liefert die Länge der
// längsten Folge direkt aufeinanderfolgender ungerader Zahlen.
func LongestOddRun(list []int) int {
	longest := 0
	next := 0

	for i := range list {
		if list[i]%2 != 0 {
			next++
		}
		if list[i]%2 == 0 {
			if next >= longest {
				longest = next
				next = 0
			}
		}
	}
	if next >= longest {
		longest = next
	}
	return longest
}
