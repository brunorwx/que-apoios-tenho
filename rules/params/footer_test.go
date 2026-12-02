package params

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// The site footer is prerendered without the engine, so its "rules last
// verified" date is written in the layout. Keep it equal to the newest
// verified_on of the latest year.
func TestFooterLastVerifiedMatchesParams(t *testing.T) {
	set := MustDefault()
	years := set.Years()
	y, _ := set.ForYear(years[len(years)-1])
	iso := y.LastVerified() // YYYY-MM-DD
	want := iso[8:10] + "/" + iso[5:7] + "/" + iso[0:4]
	b, err := os.ReadFile(filepath.Join("..", "..", "web", "src", "routes", "+layout.svelte"))
	if err != nil {
		t.Skip("web sources not available:", err)
	}
	if !strings.Contains(string(b), `data-testid="last-verified">`+want+`<`) {
		t.Errorf("footer last-verified date should be %s (newest verified_on)", want)
	}
}
