package clock

import "time"

var msk *time.Location

func init() {
	msk = time.FixedZone("MSK", 3*60*60)
}

// Now returns the current time in UTC+3
func Now() time.Time {
	return time.Now().In(msk)
}
