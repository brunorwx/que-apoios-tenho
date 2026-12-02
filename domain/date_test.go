package domain

import (
	"testing"
	"time"
)

func TestFormatDate(t *testing.T) {
	if got := FormatDate(time.Date(2021, time.September, 1, 0, 0, 0, 0, time.UTC)); got != "01/09/2021" {
		t.Errorf("FormatDate = %q", got)
	}
}
