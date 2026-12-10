package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPalindromes erwartet eine Liste von Strings.
// CountPalindromes liefert die Anzahl der Palindrome in der Liste,
// also der Strings, die vorwärts und rückwärts gelesen gleich sind.
// Groß- und Kleinschreibung wird dabei unterschieden.
// Der leere String gilt ebenfalls als Palindrom.
func CountPalindromes(list []string) int {
	result := 0

	for _, el := range list {

		// Den String el umdrehen,
		// damit man die beiden vergleichen kann.
		el_reversed := ""
		for i := range el {
			el_reversed += string(el[len(el)-1-i])
		}

		// Wenn el ein Palindrom ist ...
		if el == el_reversed {
			result++
		}

	}

	return result
}
