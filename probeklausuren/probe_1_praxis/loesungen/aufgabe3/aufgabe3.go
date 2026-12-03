package aufgabe3

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein.
*/

// LongestOddRun erwartet eine Liste von Zahlen und liefert die Länge der
// längsten Folge direkt aufeinanderfolgender ungerader Zahlen.
func LongestOddRun(list []int) int {
	longest, current := 0, 0
	for _, n := range list {
		if n%2 != 0 {
			current++
			if current > longest {
				longest = current
			}
		} else {
			current = 0
		}
	}
	return longest
}
