package aufgabe1

import "strings"

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {
	shortest := list[0]
	for i := 0; i < len(list); i++ {
		el := list[i]
		if el < shortest && strings.HasPrefix(el, "abc") {
			shortest = list[i]
		}
	}
	return shortest
}
