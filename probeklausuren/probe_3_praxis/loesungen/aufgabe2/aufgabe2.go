package aufgabe2

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CollapseRepeats erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem jede Folge direkt aufeinanderfolgender
// gleicher Zeichen durch ein einzelnes dieser Zeichen ersetzt wird.
// Alle anderen Zeichen sollen unverändert bleiben.
func CollapseRepeats(s string) string {
	result := ""
	for i := 0; i < len(s); i++ {
		if i == 0 || s[i] != s[i-1] {
			result += s[i : i+1]
		}
	}
	return result
}
