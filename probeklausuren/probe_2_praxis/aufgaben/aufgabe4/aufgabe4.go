package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// ElementSums erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die an jeder Position
// jeweils die Summe der beiden Elemente enthält.
//
// Annahmen für die Berechnung:
// Falls eine Liste kürzer ist als die andere, soll für die Berechnung der
// hinteren Werte ihr letztes Element verwendet werden.
// Für leere Listen soll für die Berechnung ggf. 0 verwendet werden.
func ElementSums(l1, l2 []int) []int {
	result := []int{}
	longer := l1
	shorter := l2
	lastint := shorter[len(shorter)-1]

	if len(l1) < len(l2) {
		shorter = l1
		longer = l2
	}

	for i := range shorter {
		result = append(result, longer[i]+shorter[i])
	}

	if len(longer) != len(shorter) {
		for i := len(shorter); i < len(longer); i++ {
			rest := longer[i] + lastint
			result = append(result, rest)
		}
	}

	return result
}
