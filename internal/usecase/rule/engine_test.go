package rule

import (
	"testing"
	"time"
	"github.com/qrave1/Inboxer/internal/application/clock"
)

func TestNewEngine(t *testing.T) {
	tests := []struct {
		name        string
		rulesConfig []byte
		wantErr     bool
		wantRules   int
	}{
		{
			            name:        "nil config uses default rules",
			            rulesConfig: nil,
			            wantErr:     false,
			            wantRules:   7,		},
		{
			name:        "empty config uses default rules",
			rulesConfig: []byte{},
			wantErr:     false,
			wantRules:   7,
		},
		{
			name:        "empty rules in config uses default",
			rulesConfig: []byte("rules: []"),
			wantErr:     false,
			wantRules:   7,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			appClock := clock.New(3)
			engine, err := NewEngine(appClock)
			if (err != nil) != tt.wantErr {
				t.Errorf("NewEngine() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if !tt.wantErr && engine != nil {
				if len(engine.rules) != tt.wantRules {
					t.Errorf("NewEngine() rules count = %v, want %v", len(engine.rules), tt.wantRules)
				}
			}
		})
	}
}

func TestEngine_Process(t *testing.T) {
	appClock := clock.New(3)
	engine, _ := NewEngine(appClock)

	tests := []struct {
		name           string
		text           string
		wantCategory   string
		wantRemindAt   bool
		wantRemindIn   time.Duration
		checkTimeDelta bool
	}{
		{
			name:         "default category for unknown text",
			text:         "просто текст",
			wantCategory: "inbox",
			wantRemindAt: false,
		},
		{
			name:         "health category",
			text:         "врач",
			wantCategory: "health",
			wantRemindAt: true,
			wantRemindIn: 24 * time.Hour,
		},
		{
			name:         "meeting category",
			text:         "встреча",
			wantCategory: "meeting",
			wantRemindAt: true,
			wantRemindIn: 2 * time.Hour,
		},
		{
			name:         "shopping category",
			text:         "покупка",
			wantCategory: "shopping",
			wantRemindAt: true,
			wantRemindIn: 6 * time.Hour,
		},
		{
			name:         "important category",
			text:         "важно",
			wantCategory: "important",
			wantRemindAt: true,
			wantRemindIn: 1 * time.Hour,
		},
		{
			name:         "case insensitive match",
			text:         "ВАЖНО",
			wantCategory: "important",
			wantRemindAt: true,
			wantRemindIn: 1 * time.Hour,
		},
		{
			name:         "partial match",
			text:         "встреча с клиентом",
			wantCategory: "meeting",
			wantRemindAt: true,
			wantRemindIn: 2 * time.Hour,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.Process(tt.text)
			if result.Category != tt.wantCategory {
				t.Errorf("Process() Category = %v, want %v", result.Category, tt.wantCategory)
			}
			if (result.RemindAt != nil) != tt.wantRemindAt {
				t.Errorf("Process() RemindAt = %v, wantRemindAt %v", result.RemindAt != nil, tt.wantRemindAt)
			}
			if tt.wantRemindAt && result.RemindAt != nil {
				expectedTime := appClock.Now().Add(tt.wantRemindIn)
				delta := expectedTime.Sub(*result.RemindAt)
				if delta < 0 {
					delta = -delta
				}
				if delta > 5*time.Second {
					t.Errorf("Process() RemindAt = %v, want ~%v (delta %v)", *result.RemindAt, expectedTime, delta)
				}
			}
		})
	}
}

func TestEngine_Process_TimeParsing(t *testing.T) {
	appClock := clock.New(3)
	engine, _ := NewEngine(appClock)
	now := appClock.Now()

	tests := []struct {
		name         string
		text         string
		wantRemindAt bool
		checkHour    int
		checkMinute  int
		checkDate    bool
		checkDay     int
		checkMonth   int
	}{
		{
			name:         "time pattern: в 11",
			text:         "встреча в 11",
			wantRemindAt: true,
			checkHour:    11,
			checkMinute:  0,
		},
		{
			name:         "time pattern: в 11:30",
			text:         "встреча в 11:30",
			wantRemindAt: true,
			checkHour:    11,
			checkMinute:  30,
		},
		{
			name:         "time pattern: в 11.30",
			text:         "встреча в 11.30",
			wantRemindAt: true,
			checkHour:    11,
			checkMinute:  30,
		},
		{
			name:         "time pattern: в 23",
			text:         "событие в 23",
			wantRemindAt: true,
			checkHour:    23,
			checkMinute:  0,
		},
		{
			name:         "date pattern: 28.11",
			text:         "событие 28.11",
			wantRemindAt: true,
			checkDate:    true,
			checkDay:     28,
			checkMonth:   11,
			checkHour:    9,
		},
		{
			name:         "date pattern: 28/11",
			text:         "событие 28/11",
			wantRemindAt: true,
			checkDate:    true,
			checkDay:     28,
			checkMonth:   11,
			checkHour:    9,
		},
		{
			name:         "date pattern: 28 ноября",
			text:         "событие 28 ноября",
			wantRemindAt: true,
			checkDate:    true,
			checkDay:     28,
			checkMonth:   11,
			checkHour:    9,
		},
		{
			name:         "date pattern: 1 января",
			text:         "новый год 1 января",
			wantRemindAt: true,
			checkDate:    true,
			checkDay:     1,
			checkMonth:   1,
			checkHour:    9,
		},
		{
			name:         "no time pattern",
			text:         "просто текст",
			wantRemindAt: false,
		},
		{
			name:         "invalid hour - no match",
			text:         "текст в 25",
			wantRemindAt: false,
		},
		{
			name:         "invalid minute - no match",
			text:         "текст в 11:60",
			wantRemindAt: false,
		},
		{
			name:         "invalid date: 32.01",
			text:         "событие 32.01",
			wantRemindAt: false,
		},
		{
			name:         "invalid date: 31.02",
			text:         "событие 31.02",
			wantRemindAt: false,
		},
		{
			name:         "invalid date: 29.02 in non-leap year",
			text:         "событие 29.02",
			wantRemindAt: false,
		},
		{
			name:         "time override from text",
			text:         "врач в 14",
			wantRemindAt: true,
			checkHour:    14,
			checkMinute:  0,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.Process(tt.text)
			if (result.RemindAt != nil) != tt.wantRemindAt {
				t.Errorf("Process() RemindAt = %v, wantRemindAt %v", result.RemindAt != nil, tt.wantRemindAt)
				return
			}
			if tt.wantRemindAt && result.RemindAt != nil {
				if tt.checkHour >= 0 {
					hour := result.RemindAt.Hour()
					if hour != tt.checkHour {
						t.Errorf("Process() RemindAt.Hour() = %v, want %v", hour, tt.checkHour)
					}
				}
				if tt.checkMinute >= 0 {
					minute := result.RemindAt.Minute()
					if minute != tt.checkMinute {
						t.Errorf("Process() RemindAt.Minute() = %v, want %v", minute, tt.checkMinute)
					}
				}
				if tt.checkDate {
					day := result.RemindAt.Day()
					month := int(result.RemindAt.Month())
					if day != tt.checkDay {
						t.Errorf("Process() RemindAt.Day() = %v, want %v", day, tt.checkDay)
					}
					if month != tt.checkMonth {
						t.Errorf("Process() RemindAt.Month() = %v, want %v", month, tt.checkMonth)
					}
				}
				if result.RemindAt.Before(now) {
					t.Errorf("Process() RemindAt = %v is before now = %v", *result.RemindAt, now)
				}
			}
		})
	}
}

func TestEngine_Process_TimeShift(t *testing.T) {
	appClock := clock.New(3)
	engine, _ := NewEngine(appClock)
	now := appClock.Now()

	tests := []struct {
		name         string
		text         string
		wantRemindAt bool
		wantFuture   bool
		checkHour    int
	}{
		{
			name:         "time pattern creates future reminder",
			text:         "встреча в 23",
			wantRemindAt: true,
			wantFuture:   true,
			checkHour:    23,
		},
		{
			name:         "date pattern creates future reminder",
			text:         "событие 31.12",
			wantRemindAt: true,
			wantFuture:   true,
			checkHour:    -1,
		},
		{
			name:         "reminder is in future",
			text:         "встреча в 12",
			wantRemindAt: true,
			wantFuture:   true,
			checkHour:    12,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.Process(tt.text)
			if (result.RemindAt != nil) != tt.wantRemindAt {
				t.Errorf("Process() RemindAt = %v, wantRemindAt %v", result.RemindAt != nil, tt.wantRemindAt)
				return
			}

			if tt.wantRemindAt && result.RemindAt != nil {
				if tt.wantFuture && result.RemindAt.Before(now) {
					t.Errorf("Process() RemindAt = %v is before now = %v", *result.RemindAt, now)
				}

				if tt.checkHour >= 0 {
					if result.RemindAt.Hour() != tt.checkHour {
						t.Errorf("Process() RemindAt.Hour() = %v, want %v", result.RemindAt.Hour(), tt.checkHour)
					}
				}
			}
		})
	}
}

func TestEngine_matches(t *testing.T) {
	appClock := clock.New(3)
	engine, _ := NewEngine(appClock)

	tests := []struct {
		name  string
		text  string
		match Match
		want  bool
	}{
		{
			name:  "exact match",
			text:  "врач",
			match: Match{Contains: []string{"врач"}},
			want:  true,
		},
		{
			name:  "partial match",
			text:  "встреча с врачом",
			match: Match{Contains: []string{"врач"}},
			want:  true,
		},
		{
			name:  "case insensitive",
			text:  "врач",
			match: Match{Contains: []string{"ВРАЧ"}},
			want:  true,
		},
		{
			name:  "no match",
			text:  "другой текст",
			match: Match{Contains: []string{"врач"}},
			want:  false,
		},
		{
			name:  "multiple keywords, one matches",
			text:  "встреча",
			match: Match{Contains: []string{"врач", "встреча"}},
			want:  true,
		},
		{
			name:  "empty keywords",
			text:  "текст",
			match: Match{Contains: []string{}},
			want:  false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := engine.matches(tt.text, tt.match)
			if got != tt.want {
				t.Errorf("matches() = %v, want %v", got, tt.want)
			}
		})
	}
}

func TestEngine_applyAction(t *testing.T) {
	appClock := clock.New(3)
	engine, _ := NewEngine(appClock)

	tests := []struct {
		name         string
		action       Action
		wantCategory string
		wantRemindAt bool
		wantRemindIn time.Duration
	}{
		{
			name:         "category only",
			action:       Action{Category: "test"},
			wantCategory: "test",
			wantRemindAt: false,
		},
		{
			name:         "category with remind_in",
			action:       Action{Category: "test", RemindIn: "2h"},
			wantCategory: "test",
			wantRemindAt: true,
			wantRemindIn: 2 * time.Hour,
		},
		{
			name:         "empty category defaults to inbox",
			action:       Action{Category: ""},
			wantCategory: "inbox",
			wantRemindAt: false,
		},
		{
			name:         "invalid remind_in duration",
			action:       Action{Category: "test", RemindIn: "invalid"},
			wantCategory: "test",
			wantRemindAt: false,
		},
		{
			name:         "zero duration",
			action:       Action{Category: "test", RemindIn: "0h"},
			wantCategory: "test",
			wantRemindAt: false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			result := engine.applyAction(tt.action)
			if result.Category != tt.wantCategory {
				t.Errorf("applyAction() Category = %v, want %v", result.Category, tt.wantCategory)
			}
			if (result.RemindAt != nil) != tt.wantRemindAt {
				t.Errorf("applyAction() RemindAt = %v, wantRemindAt %v", result.RemindAt != nil, tt.wantRemindAt)
			}
			if tt.wantRemindAt && result.RemindAt != nil {
				expectedTime := appClock.Now().Add(tt.wantRemindIn)
				delta := expectedTime.Sub(*result.RemindAt)
				if delta < 0 {
					delta = -delta
				}
				if delta > 5*time.Second {
					t.Errorf("applyAction() RemindAt = %v, want ~%v (delta %v)", *result.RemindAt, expectedTime, delta)
				}
			}
		})
	}
}

func TestParseRemindIn(t *testing.T) {
	tests := []struct {
		name    string
		input   string
		want    time.Duration
		wantErr bool
	}{
		{
			name:    "empty string",
			input:   "",
			want:    0,
			wantErr: false,
		},
		{
			name:    "valid duration: 1h",
			input:   "1h",
			want:    1 * time.Hour,
			wantErr: false,
		},
		{
			name:    "valid duration: 30m",
			input:   "30m",
			want:    30 * time.Minute,
			wantErr: false,
		},
		{
			name:    "valid duration: 24h",
			input:   "24h",
			want:    24 * time.Hour,
			wantErr: false,
		},
		{
			name:    "invalid duration",
			input:   "invalid",
			want:    0,
			wantErr: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseRemindIn(tt.input)
			if (err != nil) != tt.wantErr {
				t.Errorf("ParseRemindIn() error = %v, wantErr %v", err, tt.wantErr)
				return
			}
			if got != tt.want {
				t.Errorf("ParseRemindIn() = %v, want %v", got, tt.want)
			}
		})
	}
}
