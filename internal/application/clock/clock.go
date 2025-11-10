package clock

import "time"

type Clock struct {
	location *time.Location
}

func New(offset int) *Clock {
	return &Clock{
		location: time.FixedZone("user", offset*60*60),
	}
}

func (c *Clock) Now() time.Time {
	return time.Now().In(c.location)
}