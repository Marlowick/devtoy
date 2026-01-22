package timeformat

import (
	"fmt"
	"strings"
	"time"
)

// TimeFormatter handles timestamp conversion and formatting
type TimeFormatter interface {
	FormatNow(format string) string
	FormatUnix(timestamp int64, format string) (string, error)
}

type formatter struct{}

// NewFormatter creates a new TimeFormatter instance
func NewFormatter() TimeFormatter {
	return &formatter{}
}

// FormatNow formats the current time using the specified format string
func (f *formatter) FormatNow(format string) string {
	now := time.Now()
	goFormat := convertStrftimeToGo(format)
	timeStr := now.Format(goFormat)
	return fmt.Sprintf("%d\t%s", now.Unix(), timeStr)
}

// FormatUnix converts a Unix timestamp to a formatted time string
func (f *formatter) FormatUnix(timestamp int64, format string) (string, error) {
	// Validate timestamp range (reasonable bounds)
	if timestamp < -62135596800 || timestamp > 253402300799 {
		return "", fmt.Errorf("invalid timestamp: %d is out of valid range", timestamp)
	}

	t := time.Unix(timestamp, 0)
	goFormat := convertStrftimeToGo(format)
	
	// Validate format by attempting to format
	timeStr := t.Format(goFormat)
	if timeStr == "" {
		return "", fmt.Errorf("invalid format string: %s", format)
	}

	return fmt.Sprintf("%d\t%s", timestamp, timeStr), nil
}

// convertStrftimeToGo converts strftime-style format strings to Go time format
func convertStrftimeToGo(strftimeFormat string) string {
	// Map of strftime to Go time format
	replacements := map[string]string{
		"%Y": "2006", // 4-digit year
		"%y": "06",   // 2-digit year
		"%m": "01",   // month (01-12)
		"%d": "02",   // day of month (01-31)
		"%H": "15",   // hour (00-23)
		"%I": "03",   // hour (01-12)
		"%M": "04",   // minute (00-59)
		"%S": "05",   // second (00-59)
		"%p": "PM",   // AM/PM
		"%a": "Mon",  // abbreviated weekday
		"%A": "Monday", // full weekday
		"%b": "Jan",  // abbreviated month
		"%B": "January", // full month
		"%Z": "MST",  // timezone
		"%z": "-0700", // timezone offset
	}

	result := strftimeFormat
	for strftime, goFmt := range replacements {
		result = strings.ReplaceAll(result, strftime, goFmt)
	}

	return result
}
