package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Interleave erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die abwechselnd die Elemente aus l1 und l2 enthält,
// beginnend mit dem ersten Element von l1.
//
// Falls eine Liste länger ist als die andere, sollen ihre übrigen Elemente
// in der ursprünglichen Reihenfolge am Ende angehängt werden.
func Interleave(l1, l2 []int) []int {
	result := []int{}
	for i := 0; i < len(l1) || i < len(l2); i++ {
		if i < len(l1) {
			result = append(result, l1[i])
		}
		if i < len(l2) {
			result = append(result, l2[i])
		}
	}
	return result
}
