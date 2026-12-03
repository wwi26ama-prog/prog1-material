package aufgabe2

import "slices"

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ExcludeStringsBetween erwartet eine Liste und zwei Strings first und last.
// Die Funktion liefert eine Liste mit allen Elementen, die nicht zwischen first und last liegen.
// first und last sollen nicht zum Ergebnis gehören.
// Falls die Liste first oder last nicht enthält, oder falls last vor first vorkommt,
// soll die leere Liste geliefert werden.
func ExcludeStringsBetween(list []string, first, last string) []string {
	ausgabe := []string{}

	pos1 := -1
	pos2 := -1
	for l := range list {
		if list[l] == first {
			pos1 = l
		}
		if list[l] == last {
			pos2 = l
		}
	}

	if pos1 == -1 || pos2 == -1 || pos2 < pos1 {
		return ausgabe
	}

	for l := range list {
		if l < pos1 {
			ausgabe = append(ausgabe, list[l])
		}
		if l > pos2 {
			ausgabe = append(ausgabe, list[l])
		}
	}

	return ausgabe
}

func ExcludeStringsBetween2(list []string, first, last string) []string {
	ausgabe := []string{}

	pos1 := slices.Index(list, first)
	pos2 := slices.Index(list, last)

	if pos1 == -1 || pos2 == -1 || pos2 < pos1 {
		return ausgabe
	}

	return append(list[:pos1], list[pos2+1:]...)
}
