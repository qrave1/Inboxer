package rule

import (
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/qrave1/Inboxer/internal/application/clock"
)

type Engine struct {
	rules []Rule
	clock *clock.Clock
}

func NewEngine(clock *clock.Clock) (*Engine, error) {
	return &Engine{rules: DefaultRules(), clock: clock}, nil
}

func (e *Engine) Process(text string) Result {
	textLower := strings.ToLower(text)

	for _, rule := range e.rules {
		if e.matches(textLower, rule.Match) {
			result := e.applyAction(rule.Action)
			if parsedTime := e.parseTimeFromText(text); parsedTime != nil {
				result.RemindAt = parsedTime
			}
			return result
		}
	}

	result := Result{
		Category: "inbox",
		RemindAt: nil,
	}

	if parsedTime := e.parseTimeFromText(text); parsedTime != nil {
		result.RemindAt = parsedTime
	}

	return result
}

func (e *Engine) matches(text string, match Match) bool {
	for _, keyword := range match.Contains {
		if strings.Contains(text, strings.ToLower(keyword)) {
			return true
		}
	}

	return false
}

func (e *Engine) applyAction(action Action) Result {
	result := Result{
		Category: action.Category,
		RemindAt: nil,
	}

	if action.RemindIn != "" {
		duration, err := ParseRemindIn(action.RemindIn)
		if err == nil && duration > 0 {
			remindAt := e.clock.Now().Add(duration)
			result.RemindAt = &remindAt
		}
	}

	if result.Category == "" {
		result.Category = "inbox"
	}

	return result
}

func (e *Engine) parseTimeFromText(text string) *time.Time {
	now := e.clock.Now()
	textLower := strings.ToLower(text)

	timePattern := regexp.MustCompile(`в\s+(\d{1,2})(?:[:.](\d{2}))?`)
	datePattern1 := regexp.MustCompile(`(\d{1,2})\.(\d{1,2})`)
	datePattern2 := regexp.MustCompile(`(\d{1,2})/(\d{1,2})`)
	datePattern3 := regexp.MustCompile(`(\d{1,2})\s+(января|февраля|марта|апреля|мая|июня|июля|августа|сентября|октября|ноября|декабря)`)

	var parsedTime *time.Time

	if match := timePattern.FindStringSubmatch(textLower); match != nil {
		hour, _ := strconv.Atoi(match[1])
		if hour < 0 || hour > 23 {
			return nil
		}

		var minute int
		if match[2] != "" {
			minute, _ = strconv.Atoi(match[2])
			if minute < 0 || minute > 59 {
				return nil
			}
		}

		targetTime := time.Date(now.Year(), now.Month(), now.Day(), hour, minute, 0, 0, now.Location())
		if targetTime.Before(now) {
			targetTime = targetTime.AddDate(0, 0, 1)
		}
		parsedTime = &targetTime
	} else if match := datePattern1.FindStringSubmatch(text); match != nil {
		day, _ := strconv.Atoi(match[1])
		month, _ := strconv.Atoi(match[2])
		if day >= 1 && day <= 31 && month >= 1 && month <= 12 {
			targetTime := time.Date(now.Year(), time.Month(month), day, 9, 0, 0, 0, now.Location())
			if targetTime.Day() != day || targetTime.Month() != time.Month(month) {
				return nil
			}
			if targetTime.Before(now) {
				targetTime = targetTime.AddDate(1, 0, 0)
			}
			parsedTime = &targetTime
		}
	} else if match := datePattern2.FindStringSubmatch(text); match != nil {
		day, _ := strconv.Atoi(match[1])
		month, _ := strconv.Atoi(match[2])
		if day >= 1 && day <= 31 && month >= 1 && month <= 12 {
			targetTime := time.Date(now.Year(), time.Month(month), day, 9, 0, 0, 0, now.Location())
			if targetTime.Day() != day || targetTime.Month() != time.Month(month) {
				return nil
			}
			if targetTime.Before(now) {
				targetTime = targetTime.AddDate(1, 0, 0)
			}
			parsedTime = &targetTime
		}
	} else if match := datePattern3.FindStringSubmatch(textLower); match != nil {
		day, _ := strconv.Atoi(match[1])
		monthNames := map[string]int{
			"января": 1, "февраля": 2, "марта": 3, "апреля": 4,
			"мая": 5, "июня": 6, "июля": 7, "августа": 8,
			"сентября": 9, "октября": 10, "ноября": 11, "декабря": 12,
		}
		if month, ok := monthNames[match[2]]; ok && day >= 1 && day <= 31 {
			targetTime := time.Date(now.Year(), time.Month(month), day, 9, 0, 0, 0, now.Location())
			if targetTime.Day() != day || targetTime.Month() != time.Month(month) {
				return nil
			}
			if targetTime.Before(now) {
				targetTime = targetTime.AddDate(1, 0, 0)
			}
			parsedTime = &targetTime
		}
	}

	return parsedTime
}
