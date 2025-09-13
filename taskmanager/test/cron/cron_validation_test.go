package utils

import (
	"testing"

	"github.com/neversi/solana-hackaton/taskmanager/internal/utils"
)

func TestValidateCronExpression(t *testing.T) {
	tests := []struct {
		name        string
		cronExpr    string
		shouldError bool
	}{
		// Valid 5-field expressions
		{"Every minute", "* * * * *", false},
		{"Every hour", "0 * * * *", false},
		{"Every day at midnight", "0 0 * * *", false},
		{"Every Monday at 9 AM", "0 9 * * 1", false},
		{"Every 5 minutes", "*/5 * * * *", false},
		{"Every weekday at 6 PM", "0 18 * * 1-5", false},
		{"Specific times", "0 9,17 * * *", false},
		{"With month names", "0 12 1 JAN *", false},
		{"With weekday names", "0 9 * * MON", false},

		// Valid 6-field expressions
		{"Every second", "* * * * * *", false},
		{"Every 30 seconds", "*/30 * * * * *", false},
		{"Daily at specific time", "0 30 14 * * *", false},

		// Special characters
		{"Question mark for day", "0 0 ? * 1", false},
		{"Last day of month", "0 0 L * *", false},
		{"Weekday near 15th", "0 0 15W * *", false},
		{"First Monday of month", "0 9 * * 1#1", false},
		{"Last Friday of month", "0 17 * * 5L", false},

		// Invalid expressions
		{"Empty string", "", true},
		{"Too few fields", "* * *", true},
		{"Too many fields", "* * * * * * *", true},
		{"Invalid minute", "60 * * * *", true},
		{"Invalid hour", "0 25 * * *", true},
		{"Invalid day", "0 0 32 * *", true},
		{"Invalid month", "0 0 1 13 *", true},
		{"Invalid weekday", "0 0 * * 8", true},
		{"Invalid range", "0 25-30 * * *", true},
		{"Invalid step", "*/0 * * * *", true},
		{"Invalid step syntax", "*// * * * *", true},
		{"Invalid list", "0,60 * * * *", true},
		{"Question mark in wrong field", "? * * * *", true},
		{"Invalid month name", "0 0 1 XXX *", true},
		{"Invalid weekday name", "0 0 * * XXX", true},
		{"Invalid special char", "0 0 1X * *", true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := utils.ValidateCronExpression(tt.cronExpr)
			if tt.shouldError && err == nil {
				t.Errorf("Expected error for expression %q, but got none", tt.cronExpr)
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error for expression %q, but got: %v", tt.cronExpr, err)
			}
		})
	}
}

func TestValidateCronField(t *testing.T) {
	tests := []struct {
		name        string
		field       string
		fieldName   string
		min         int
		max         int
		shouldError bool
	}{
		{"Wildcard", "*", "minute", 0, 59, false},
		{"Valid number", "30", "minute", 0, 59, false},
		{"Number at min", "0", "minute", 0, 59, false},
		{"Number at max", "59", "minute", 0, 59, false},
		{"Number below min", "-1", "minute", 0, 59, true},
		{"Number above max", "60", "minute", 0, 59, true},
		{"Valid range", "10-20", "minute", 0, 59, false},
		{"Invalid range order", "20-10", "minute", 0, 59, true},
		{"Valid step", "*/5", "minute", 0, 59, false},
		{"Valid range step", "10-20/2", "minute", 0, 59, false},
		{"Invalid step", "*/0", "minute", 0, 59, true},
		{"Valid list", "1,5,10", "minute", 0, 59, false},
		{"Invalid list item", "1,60,10", "minute", 0, 59, true},
		{"Question mark in day", "?", "day", 1, 31, false},
		{"Question mark in minute", "?", "minute", 0, 59, true},
		{"Month name", "JAN", "month", 1, 12, false},
		{"Invalid month name", "XXX", "month", 1, 12, true},
		{"Weekday name", "MON", "weekday", 0, 7, false},
		{"Invalid weekday name", "XXX", "weekday", 0, 7, true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := utils.ValidateCronField(tt.field, tt.fieldName, tt.min, tt.max)
			if tt.shouldError && err == nil {
				t.Errorf("Expected error for field %q, but got none", tt.field)
			}
			if !tt.shouldError && err != nil {
				t.Errorf("Expected no error for field %q, but got: %v", tt.field, err)
			}
		})
	}
}
