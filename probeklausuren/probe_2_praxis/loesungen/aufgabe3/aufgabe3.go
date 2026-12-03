package aufgabe3

import "math"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountSquares erwartet eine Liste von Zahlen.
// CountSquares liefert die Anzahl der Quadratzahlen in der Liste.
func CountSquares(list []int) int {
	if len(list) == 0 {
		return 0
	}
	head, result := list[0], CountSquares(list[1:])
	if IsSquare(head) {
		result++
	}
	return result
}

func IsSquare(n int) bool {
	r := int(math.Sqrt(float64(n)))
	return r*r == n
}
