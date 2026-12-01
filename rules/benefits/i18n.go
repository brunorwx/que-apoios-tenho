package benefits

import (
	"fmt"

	"github.com/brunorwx/que-apoios-tenho/domain"
)

// tr renders a user-facing message in the household's language. The PT-PT
// format string is the key; translations live in messagesEN. A test parses
// this package and fails if a tr() key has no English entry.
func tr(h domain.Household, format string, args ...any) string {
	if h.Lang == domain.LangEN {
		if en, ok := messagesEN[format]; ok {
			format = en
		}
	}
	if len(args) == 0 {
		return format // literal text: a "%" here is a percent sign, not a verb
	}
	return fmt.Sprintf(format, args...)
}
