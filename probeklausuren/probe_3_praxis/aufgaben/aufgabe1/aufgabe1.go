package aufgabe1

import "slices"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// EvenSuffix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" endet und die nur gerade Zahlen enthält.
func EvenSuffix(list []int) []int {
	result := []int{}

	for i := len(list) - 1; i >= 0; i-- {
		if list[i]%2 == 0 {
			result = append(result, list[i])
		}
		if list[i]%2 != 0 && i > 0 {
			break
		}
	}
	slices.Reverse(result)
	return result
}
