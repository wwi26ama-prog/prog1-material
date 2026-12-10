package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// PickElements erwartet zwei int-Listen list und positions.
// Sie liefert eine Liste mit den Elementen von list, die an den in positions
// angegebenen Positionen stehen, und zwar in der Reihenfolge von positions.
// Positionen dürfen mehrfach vorkommen.
//
// Positionen, die es in list nicht gibt, sollen ignoriert werden.
func PickElements(list, positions []int) []int {
	result := []int{}
	for _, pos := range positions {
		if pos >= 0 && pos < len(list) {
			result = append(result, list[pos])
		}
	}
	return result
}
