package aufgabe5

/*
AUFGABENSTELLUNG: Vervollständigen Sie die Methode
für den Datentyp, der unten definiert ist.
MAX. PUNKTE: 5
*/

// GreaterThan prüft, ob c nach den Skat-Regeln größer ist als other.
// Dies ist dann der Fall, wenn die Farben (Suit) gleich sind und
// der Rang größer als bei other ist.
func (c Card) GreaterThan(other Card) bool {

	if c.Suit == other.Suit {
		if c.Rank > other.Rank {
			return true
		}
		if c.Rank <= other.Rank {
			return false
		}
	}
	if c.Suit != other.Suit {
		return false
	}
	return false
}

type Card struct {
	Suit int
	Rank int
}
