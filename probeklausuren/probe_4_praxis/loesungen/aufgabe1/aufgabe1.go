package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// AscendingPrefix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" beginnt und die streng
// aufsteigend sortiert ist, in der also jedes Element größer
// als sein Vorgänger ist.
func AscendingPrefix(list []int) []int {
	result := []int{}
	for i := 0; i < len(list); i++ {
		if i > 0 && list[i] <= list[i-1] {
			break
		}
		result = append(result, list[i])
	}
	return result
}
