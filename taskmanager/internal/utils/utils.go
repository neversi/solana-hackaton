package utils

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"github.com/neversi/solana-hackaton/taskmanager/internal/models"
	"github.com/neversi/solana-hackaton/taskmanager/internal/types"
	pb "github.com/neversi/solana-hackaton/taskmanager/pkg/pb/taskmanager"

	"google.golang.org/protobuf/encoding/protojson"
)

func ProtoToJson(pb *pb.TaskPayload) (string, error) {
	options := protojson.MarshalOptions{
		Multiline:       false,
		EmitUnpopulated: true,
	}

	jsonBytes, err := options.Marshal(pb)
	if err != nil {
		return "", err
	}
	return string(jsonBytes), nil
}

func MapToProtoPayload(jMap map[string]any) (*pb.TaskPayload, error) {
	b, err := json.Marshal(jMap)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal task payload: %v", err)
	}

	var payload pb.TaskPayload
	if err = protojson.Unmarshal(b, &payload); err != nil {
		return nil, fmt.Errorf("failed to unmarshal task payload: %v", err)
	}

	return &payload, nil
}

func ConvertToPbTask(task *models.Task) (*pb.TaskResponse, error) {
	payload, err := MapToProtoPayload(task.TaskPayload)
	if err != nil {
		return nil, fmt.Errorf("failed to unmarshal task payload: %v", err)
	}

	return &pb.TaskResponse{
		TaskId:  task.Id.String(),
		Payload: payload,
	}, nil
}

func ConvertPriorityToType(priority int32) types.Priority {
	switch priority {
	case 3:
		return types.PriorityHigh
	case 2:
		return types.PriorityMedium
	case 1:
		return types.PriorityLow
	default:
		return types.PriorityMedium
	}
}

func ConvertStatusToPB(status types.TaskStatus) pb.TaskStatus {
	switch status {
	case types.StatusInProgress:
		return pb.TaskStatus_IN_PROGRESS
	case types.StatusCompleted:
		return pb.TaskStatus_COMPLETED
	case types.StatusFailed:
		return pb.TaskStatus_FAILED
	default:
		return pb.TaskStatus_FAILED
	}
}

// ValidateCronExpression validates if the given string is a valid cron expression
// Supports both 5-field (minute hour day month weekday) and 6-field (second minute hour day month weekday) formats
func ValidateCronExpression(cronExpr string) error {
	if cronExpr == "" {
		return fmt.Errorf("cron expression cannot be empty")
	}

	fields := strings.Fields(cronExpr)

	// Support both 5-field and 6-field cron expressions
	if len(fields) != 5 && len(fields) != 6 {
		return fmt.Errorf("cron expression must have 5 or 6 fields, got %d", len(fields))
	}

	// Define field ranges for validation
	var fieldRanges []struct {
		name     string
		min, max int
	}

	if len(fields) == 6 {
		// 6-field format: second minute hour day month weekday
		fieldRanges = []struct {
			name     string
			min, max int
		}{
			{"second", 0, 59},
			{"minute", 0, 59},
			{"hour", 0, 23},
			{"day", 1, 31},
			{"month", 1, 12},
			{"weekday", 0, 7}, // 0 and 7 both represent Sunday
		}
	} else {
		// 5-field format: minute hour day month weekday
		fieldRanges = []struct {
			name     string
			min, max int
		}{
			{"minute", 0, 59},
			{"hour", 0, 23},
			{"day", 1, 31},
			{"month", 1, 12},
			{"weekday", 0, 7}, // 0 and 7 both represent Sunday
		}
	}

	// Validate each field
	for i, field := range fields {
		if err := ValidateCronField(field, fieldRanges[i].name, fieldRanges[i].min, fieldRanges[i].max); err != nil {
			return fmt.Errorf("invalid %s field: %v", fieldRanges[i].name, err)
		}
	}

	return nil
}

// validateCronField validates a single cron field
func ValidateCronField(field, fieldName string, min, max int) error {
	// Handle wildcard
	if field == "*" {
		return nil
	}

	// Handle question mark (used for day and weekday)
	if field == "?" {
		if fieldName == "day" || fieldName == "weekday" {
			return nil
		}
		return fmt.Errorf("'?' can only be used in day or weekday fields")
	}

	// Handle step values (e.g., */5, 0-10/2)
	if strings.Contains(field, "/") {
		parts := strings.Split(field, "/")
		if len(parts) != 2 {
			return fmt.Errorf("invalid step syntax")
		}

		step, err := strconv.Atoi(parts[1])
		if err != nil || step <= 0 {
			return fmt.Errorf("step value must be a positive integer")
		}

		// Validate the range part before the step
		if parts[0] != "*" {
			return ValidateCronField(parts[0], fieldName, min, max)
		}
		return nil
	}

	// Handle ranges (e.g., 1-5)
	if strings.Contains(field, "-") {
		parts := strings.Split(field, "-")
		if len(parts) != 2 {
			return fmt.Errorf("invalid range syntax")
		}

		start, err1 := strconv.Atoi(parts[0])
		end, err2 := strconv.Atoi(parts[1])

		if err1 != nil || err2 != nil {
			return fmt.Errorf("range values must be integers")
		}

		if start > end {
			return fmt.Errorf("range start (%d) cannot be greater than end (%d)", start, end)
		}

		if start < min || end > max {
			return fmt.Errorf("range values must be between %d and %d", min, max)
		}

		return nil
	}

	// Handle lists (e.g., 1,3,5)
	if strings.Contains(field, ",") {
		values := strings.Split(field, ",")
		for _, value := range values {
			if err := ValidateCronField(strings.TrimSpace(value), fieldName, min, max); err != nil {
				return err
			}
		}
		return nil
	}

	// Handle month names (JAN, FEB, etc.)
	if fieldName == "month" {
		monthNames := map[string]int{
			"JAN": 1, "FEB": 2, "MAR": 3, "APR": 4, "MAY": 5, "JUN": 6,
			"JUL": 7, "AUG": 8, "SEP": 9, "OCT": 10, "NOV": 11, "DEC": 12,
		}
		if val, exists := monthNames[strings.ToUpper(field)]; exists {
			if val < min || val > max {
				return fmt.Errorf("month value must be between %d and %d", min, max)
			}
			return nil
		}
	}

	// Handle weekday names (SUN, MON, etc.)
	if fieldName == "weekday" {
		weekdayNames := map[string]int{
			"SUN": 0, "MON": 1, "TUE": 2, "WED": 3, "THU": 4, "FRI": 5, "SAT": 6,
		}
		if val, exists := weekdayNames[strings.ToUpper(field)]; exists {
			if val < min || val > max {
				return fmt.Errorf("weekday value must be between %d and %d", min, max)
			}
			return nil
		}
	}

	// Handle special characters for day field (L, W, etc.)
	if fieldName == "day" {
		// Last day of month
		if field == "L" {
			return nil
		}
		// Weekday (nearest weekday to the given day)
		if strings.HasSuffix(field, "W") {
			dayStr := strings.TrimSuffix(field, "W")
			day, err := strconv.Atoi(dayStr)
			if err != nil || day < 1 || day > 31 {
				return fmt.Errorf("invalid weekday syntax")
			}
			return nil
		}
	}

	// Handle special characters for weekday field
	if fieldName == "weekday" {
		// Last specific weekday (e.g., 5L for last Friday)
		if strings.HasSuffix(field, "L") {
			weekdayStr := strings.TrimSuffix(field, "L")
			weekday, err := strconv.Atoi(weekdayStr)
			if err != nil || weekday < 0 || weekday > 7 {
				return fmt.Errorf("invalid last weekday syntax")
			}
			return nil
		}
	}

	// Handle nth weekday (e.g., 1#3 for first Tuesday of the month)
	if fieldName == "weekday" && strings.Contains(field, "#") {
		parts := strings.Split(field, "#")
		if len(parts) != 2 {
			return fmt.Errorf("invalid nth weekday syntax")
		}

		weekday, err1 := strconv.Atoi(parts[0])
		nth, err2 := strconv.Atoi(parts[1])

		if err1 != nil || err2 != nil {
			return fmt.Errorf("nth weekday values must be integers")
		}

		if weekday < 0 || weekday > 7 || nth < 1 || nth > 5 {
			return fmt.Errorf("invalid nth weekday values")
		}

		return nil
	}

	// Handle numeric values
	value, err := strconv.Atoi(field)
	if err != nil {
		return fmt.Errorf("field must be a number, wildcard (*), or valid special character")
	}

	if value < min || value > max {
		return fmt.Errorf("value %d must be between %d and %d", value, min, max)
	}

	return nil
}
