package aufgabe5

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Methode,
 * die auf dem darunter definierten Datentyp arbeitet.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Contains prüft, ob der Punkt mit den Koordinaten x und y
// im Rechteck r liegt. Punkte auf dem Rand gehören zum Rechteck.
func (r Rect) Contains(x, y int) bool {
	result := false
	result = x >= r.X && x <= r.X+r.Width &&
		y >= r.Y && y <= r.Y+r.Height
	return result
}

// Rect repräsentiert ein Rechteck, dessen Seiten parallel zu den Achsen liegen.
// X und Y sind die Koordinaten der linken unteren Ecke,
// Width und Height die Breite und Höhe (beide >= 0).
type Rect struct {
	X      int
	Y      int
	Width  int
	Height int
}
