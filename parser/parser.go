package parser

import (
	"fmt"
	"os"
	"project/db"
	"strconv"
	"strings"
	"time"
)

type ParseErrorType string

const (
	ErrorTypeFormat ParseErrorType = "format"
	ErrorTypeError  ParseErrorType = "error"
)

type ParseError struct {
	Type     ParseErrorType
	Line     int
	Message  string
	Columns  int
	Expected int
	IsFatal  bool
}

func (e *ParseError) Error() string {
	if e.IsFatal {
		return fmt.Sprintf("file format error: %s", e.Message)
	}
	return fmt.Sprintf("line %d: %s (got %d columns, expected %d)",
		e.Line, e.Message, e.Columns, e.Expected)
}

type ParseResult struct {
	Messages []db.DeviceMessage
	Errors   []ParseError
	Success  bool
}

func ParseTSV(filePath string) (*ParseResult, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read file '%s': %w", filePath, err)
	}

	content := string(data)
	if strings.HasPrefix(content, "\ufeff") {
		content = strings.TrimPrefix(content, "\ufeff")
	}

	lines := strings.Split(content, "\n")

	if len(lines) < 2 {
		return nil, &ParseError{
			Type:    ErrorTypeFormat,
			Message: "file has less than 2 lines (needs header + data)",
			IsFatal: true,
		}
	}

	header := strings.TrimSpace(lines[0])
	if header == "" {
		return nil, &ParseError{
			Type:    ErrorTypeFormat,
			Message: "header line is empty or missing",
			IsFatal: true,
		}
	}

	headerFields := strings.Split(header, "\t")
	if len(headerFields) < 15 {
		return nil, &ParseError{
			Type:     ErrorTypeFormat,
			Message:  fmt.Sprintf("header has insufficient columns (got %d, expected at least 15)", len(headerFields)),
			Columns:  len(headerFields),
			Expected: 15,
			IsFatal:  true,
		}
	}

	var messages []db.DeviceMessage
	var errors []ParseError
	validRecords := 0

	for i := 1; i < len(lines); i++ {
		line := strings.ReplaceAll(lines[i], "\r", "")
		line = strings.TrimSpace(line)

		if line == "" {
			continue
		}

		fields := strings.Split(line, "\t")

		if len(fields) < 10 {
			errors = append(errors, ParseError{
				Type:     ErrorTypeFormat,
				Line:     i + 1,
				Message:  fmt.Sprintf("insufficient columns in data row (got %d, expected at least 10)", len(fields)),
				Columns:  len(fields),
				Expected: 10,
				IsFatal:  true,
			})
			continue
		}

		for len(fields) < 15 {
			fields = append(fields, "")
		}
		if len(fields) > 15 {
			fields = fields[:15]
		}

		trimmedGUID := strings.TrimSpace(fields[3])
		if trimmedGUID == "" {
			errors = append(errors, ParseError{
				Type:    ErrorTypeError,
				Line:    i + 1,
				Message: "missing unit_guid (critical field)",
				IsFatal: false,
			})
			continue
		}

		message := db.DeviceMessage{
			Number:      parseInt(fields[0]),
			MQTT:        strings.TrimSpace(fields[1]),
			Inventory:   strings.TrimSpace(fields[2]),
			UnitGUID:    trimmedGUID,
			MessageID:   strings.TrimSpace(fields[4]),
			Text:        strings.TrimSpace(fields[5]),
			Context:     strings.TrimSpace(fields[6]),
			Class:       strings.TrimSpace(fields[7]),
			Level:       parseInt(fields[8]),
			Area:        strings.TrimSpace(fields[9]),
			Addr:        strings.TrimSpace(fields[10]),
			Block:       strings.TrimSpace(fields[11]),
			Type:        strings.TrimSpace(fields[12]),
			Bit:         strings.TrimSpace(fields[13]),
			InvertBit:   strings.TrimSpace(fields[14]),
			ProcessedAt: time.Now(),
		}

		messages = append(messages, message)
		validRecords++
	}

	if validRecords == 0 && len(errors) == 0 {
		return nil, &ParseError{
			Type:    ErrorTypeFormat,
			Message: "no valid records found in file",
			IsFatal: true,
		}
	}

	return &ParseResult{
		Messages: messages,
		Errors:   errors,
		Success:  len(errors) == 0 || (len(errors) > 0 && !hasFatalError(errors)),
	}, nil
}

func hasFatalError(errors []ParseError) bool {
	for _, err := range errors {
		if err.IsFatal {
			return true
		}
	}
	return false
}

func parseInt(s string) int {
	s = strings.TrimSpace(s)
	if s == "" || s == "n" || s == "N" {
		return 0
	}
	if i, err := strconv.Atoi(s); err == nil {
		return i
	}
	return 0
}
