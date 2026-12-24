package registration

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/unicode/norm"
)

// SearchText is what the staff search matches for a registrant: the full
// name, the document and the email, one per line so a search never spans two.
func SearchText(firstName, lastName, document, email string) string {
	return strings.Join([]string{
		FoldSearch(firstName + " " + lastName),
		FoldSearch(document),
		FoldSearch(email),
	}, "\n")
}

// FoldSearch case folds text, drops its accents and collapses its spaces, so
// stored text and search input compare equal.
func FoldSearch(text string) string {
	return strings.Join(strings.Fields(foldText(text)), " ")
}

// foldText case folds text first, since folding can add accents ("İ" is "i̇"),
// then drops the accents of its decomposed form.
func foldText(text string) string {
	var out strings.Builder

	for _, r := range norm.NFD.String(cases.Fold().String(text)) {
		if !unicode.Is(unicode.Mn, r) {
			out.WriteRune(r)
		}
	}

	return out.String()
}
