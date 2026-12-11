package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// PrefixBelow10 erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" beginnt und die nur Zahlen < 10 enthält.
func PrefixBelow10(list []int) []int {
	solution := []int{}

	for _, value := range list {
		if value < 10 {
			solution = append(solution, value)
		}
		if value >= 10 {
			break
		}
	}
	return solution
}
