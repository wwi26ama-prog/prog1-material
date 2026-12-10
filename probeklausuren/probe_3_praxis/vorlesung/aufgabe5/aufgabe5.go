package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Methode,
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Before prüft, ob das Datum d zeitlich vor dem Datum other liegt.
// Sind beide Daten gleich, soll false geliefert werden.
func (d Date) Before(other Date) bool {

	if d.Year < other.Year {
		return true
	}
	if d.Year == other.Year {
		if d.Month < other.Month {
			return true
		}
		if d.Month == other.Month {
			if d.Day < other.Day {
				return true
			}
		}
	}

	return false
}

// Date repräsentiert ein Kalenderdatum.
type Date struct {
	Day   int
	Month int
	Year  int
}
