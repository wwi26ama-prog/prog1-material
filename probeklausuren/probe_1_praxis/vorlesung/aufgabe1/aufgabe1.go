package aufgabe1

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {
	result := ""
	for _, s := range list {
		if len(s) >= 3 && s[:3] == "abc" {
			if len(s) < len(result) {
				result = s
			}
		}
	}
	return result
}
