package aufgabe3

import "math"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountSquares erwartet eine Liste von Zahlen.
// CountSquares liefert die Anzahl der Quadratzahlen in der Liste.
func CountSquares(list []int) int {
	result := 0
	for _, n := range list {
		if IsSquare(n) {
			result++
		}
	}
	return result
}

func IsSquare(n int) bool {
	r := int(math.Sqrt(float64(n)))
	return r*r == n
}
