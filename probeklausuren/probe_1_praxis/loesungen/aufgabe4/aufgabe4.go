package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {
	result := []int{}
	for i := 0; i < len(l1) && i < len(l2); i++ {
		greater := l1[i]
		if l2[i] > greater {
			greater = l2[i]
		}
		result = append(result, greater)
	}
	if len(l1) > len(l2) {
		result = append(result, l1[len(l2):]...)
	} else {
		result = append(result, l2[len(l1):]...)
	}
	return result
}
