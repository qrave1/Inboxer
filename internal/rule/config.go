package rule

import (
	"time"
)

type Config struct {
	Rules []Rule `yaml:"rules"`
}

type Rule struct {
	Match  Match  `yaml:"match"`
	Action Action `yaml:"action"`
}

type Match struct {
	Contains []string `yaml:"contains"`
}

type Action struct {
	Category string `yaml:"category"`
	RemindIn string `yaml:"remind_in"`
}

type Result struct {
	Category string
	RemindAt *time.Time
}

func ParseRemindIn(remindIn string) (time.Duration, error) {
	if remindIn == "" {
		return 0, nil
	}

	return time.ParseDuration(remindIn)
}
