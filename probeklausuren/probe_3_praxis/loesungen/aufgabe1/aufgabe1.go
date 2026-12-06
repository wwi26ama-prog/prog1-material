package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// EvenSuffix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" endet und die nur gerade Zahlen enthält.
func EvenSuffix(list []int) []int {
	result := []int{}
	start := len(list)
	for start > 0 && list[start-1]%2 == 0 {
		start--
	}
	result = append(result, list[start:]...)
	return result
}
