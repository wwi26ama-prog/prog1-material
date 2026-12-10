package aufgabe2

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// SwapPairs erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem jeweils zwei aufeinanderfolgende Zeichen
// vertauscht werden: das erste mit dem zweiten, das dritte mit dem vierten usw.
// Hat s eine ungerade Länge, bleibt das letzte Zeichen an seiner Stelle.
func SwapPairs(s string) string {
	result := ""
	for i := 0; i+1 < len(s); i += 2 {
		result += s[i+1:i+2] + s[i:i+1]
	}
	if len(s)%2 == 1 {
		result += s[len(s)-1:]
	}
	return result
}
