package aufgabe6

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// SameElements erwartet zwei int-Listen l1 und l2.
// Die Funktion liefert true, falls l2 eine Umordnung von l1 ist,
// falls also beide Listen dieselben Elemente gleich oft enthalten.
// Die Reihenfolge der Elemente spielt dabei keine Rolle.
func SameElements(l1, l2 []int) bool {
	result := false
	result = len(l1) == len(l2)
	for _, el := range l1 {
		if Count(l1, el) != Count(l2, el) {
			result = false
		}
	}
	return result
}

func Count(list []int, x int) int {
	result := 0
	for _, el := range list {
		if el == x {
			result++
		}
	}
	return result
}
