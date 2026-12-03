package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein!
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {
	result := []int{}

	min := len(l1)
	if len(l2) < min {
		min = len(l2)
	}

	for i := range min {
		if l1[i] > l2[i] {
			result = append(result, l1[i])
		} else {
			result = append(result, l2[i])
		}
	}

	result = append(result, l1[min:]...)
	result = append(result, l2[min:]...)

	return result
}
