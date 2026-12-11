package aufgabe2

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ExcludeStringsBetween erwartet eine Liste und zwei Strings first und last.
// Die Funktion liefert eine Liste mit allen Elementen, die nicht zwischen first und last liegen.
// first und last sollen nicht zum Ergebnis gehören.
// Falls die Liste first oder last nicht enthält, oder falls last vor first vorkommt,
// soll die leere Liste geliefert werden.
func ExcludeStringsBetween(list []string, first, last string) []string {
	result := []string{}
	start := 1000
	end := 1000

	for i := range list {
		if list[i] == first {
			start = i
		}
		if list[i] == last {
			end = i
		}
	}
	if start < end && start != 1000 && end != 1000 {
		startvalue := list[:start]
		endvalue := list[end+1:]
		result = append(result, startvalue...)
		result = append(result, endvalue...)
	} else {
		return []string{}
	}
	return result
}
