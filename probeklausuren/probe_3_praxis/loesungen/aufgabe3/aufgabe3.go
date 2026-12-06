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
	for _, s := range list {
		if IsPalindrome(s) {
			result++
		}
	}
	return result
}

func IsPalindrome(s string) bool {
	for i := 0; i < len(s)/2; i++ {
		if s[i] != s[len(s)-1-i] {
			return false
		}
	}
	return true
}
