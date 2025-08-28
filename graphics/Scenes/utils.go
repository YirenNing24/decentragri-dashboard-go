package scenes

import (
	"fmt"
	"strconv"
	"time"
	"unicode"
)

func FormatTime(timeData string) string {
	parsedTime, _ := time.Parse(time.RFC3339, timeData)

	// Format to "June 4, 2025"
	formatted := parsedTime.Format("January 2, 2006")

	return formatted
}

// FormatRequestTime handles the date format from the API that includes timezone in square brackets
// Example input: "2025-07-22T20:27:08.100647+00:00[Etc/UTC]"
func FormatRequestTime(timeData string) string {
	// First try to parse with the exact format from the API
	parsedTime, err := time.Parse("2006-01-02T15:04:05.999999999-07:00[Etc/UTC]", timeData)
	if err != nil {
		// If that fails, try with the timezone abbreviation format
		parsedTime, err = time.Parse("2006-01-02T15:04:05.999999999-07:00[MST]", timeData)
		if err != nil {
			// If that fails, try to parse just the main part of the timestamp (before the [)
			if len(timeData) > 0 && timeData[len(timeData)-1] == ']' {
				if idx := len(timeData) - 1; idx >= 0 && timeData[idx] == '[' {
					timeData = timeData[:idx]
				}
			}
			// Try parsing as RFC3339
			parsedTime, err = time.Parse(time.RFC3339, timeData)
			if err != nil {
				// If all else fails, return the original string or an error message
				return timeData
			}
		}
	}

	// Format to "January 2, 2006, 3:04 PM" for better readability
	return parsedTime.Format("January 2, 2006, 3:04 PM")
}

// CapitalizeFirst returns a new string with the first character capitalized
func CapitalizeFirst(s string) string {
	if len(s) == 0 {
		return s
	}
	// Convert first character to uppercase and combine with the rest of the string
	return string(unicode.ToUpper(rune(s[0]))) + s[1:]
}


// Validates the date and time strings and returns combined time or error
func validateDateTime(dateStr, timeStr string) error {
	// Parse the date (expected format: "01-02-2006" for MM-DD-YYYY)
	_, err := time.Parse("01-02-2006", dateStr)
	if err != nil {
		return fmt.Errorf("invalid date format. Expected 'MM-DD-YYYY': %w", err)
	}
	
	// Parse the time (expected format: "15:04")
	_, err = time.Parse("15:04", timeStr)
	if err != nil {
		return fmt.Errorf("invalid time format. Expected 'HH:MM': %w", err)
	}
	
	return nil
}

// Combines date and time strings and returns Unix timestamp in milliseconds
func combineDateTimeToUnix(dateStr, timeStr string) (int64, error) {
	// Parse the date and time (MM-DD-YYYY HH:MM)
	t, err := time.Parse("01-02-2006 15:04", fmt.Sprintf("%s %s", dateStr, timeStr))
	if err != nil {
		return 0, fmt.Errorf("unable to parse datetime: %w", err)
	}
	// Return Unix timestamp in milliseconds
	return t.Unix() * 1000, nil
}

// Formats date and time strings to a human-readable format
func formatDateTime(dateStr, timeStr string) (string, error) {
	t, err := time.Parse("01-02-2006 15:04", fmt.Sprintf("%s %s", dateStr, timeStr))
	if err != nil {
		return "", fmt.Errorf("unable to format datetime: %w", err)
	}
	return t.Format("January 2, 2006, 3:04 PM"), nil
}


func validateQuantity(q string) bool {
	if q == "" {
		return false
	}
	_, err := strconv.ParseUint(q, 10, 64)
	return err == nil
}