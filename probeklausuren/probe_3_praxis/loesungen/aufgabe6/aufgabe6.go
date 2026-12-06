package aufgabe6

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Duplicates erwartet eine int-Liste list.
// Die Funktion liefert eine int-Liste mit allen Elementen,
// die in list mehrfach vorkommen.
// Jedes dieser Elemente soll im Ergebnis nur einmal stehen,
// und zwar in der Reihenfolge ihres ersten Vorkommens in list.
func Duplicates(list []int) []int {
	result := []int{}
	for _, el := range list {
		if Count(list, el) > 1 && Count(result, el) == 0 {
			result = append(result, el)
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
