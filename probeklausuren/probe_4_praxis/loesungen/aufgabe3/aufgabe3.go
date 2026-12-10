package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPeaks erwartet eine Liste von Zahlen.
// CountPeaks liefert die Anzahl der Gipfel in der Liste.
// Ein Gipfel ist ein Element, das einen linken und einen rechten Nachbarn hat
// und größer als beide Nachbarn ist.
// Das erste und das letzte Element sind also nie Gipfel.
func CountPeaks(list []int) int {
	result := 0
	for i := 1; i+1 < len(list); i++ {
		if list[i] > list[i-1] && list[i] > list[i+1] {
			result++
		}
	}
	return result
}
