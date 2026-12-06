package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Methode,
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Before prüft, ob das Datum d zeitlich vor dem Datum other liegt.
// Sind beide Daten gleich, soll false geliefert werden.
func (d Date) Before(other Date) bool {
	result := false
	if d.Year != other.Year {
		result = d.Year < other.Year
	} else if d.Month != other.Month {
		result = d.Month < other.Month
	} else {
		result = d.Day < other.Day
	}
	return result
}

// Date repräsentiert ein Kalenderdatum.
type Date struct {
	Day   int
	Month int
	Year  int
}
