package domain

import "time"

// dateLayout is the PT-PT day/month/year format, also used in English copy.
const dateLayout = "02/01/2006"

// FormatDate formats a date as "01/09/2021".
func FormatDate(t time.Time) string { return t.Format(dateLayout) }
