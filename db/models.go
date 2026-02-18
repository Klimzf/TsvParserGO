package db

import "time"

type DeviceMessage struct {
	ID           int64     `db:"id"`
	Number       int       `db:"number"`
	MQTT         string    `db:"mqtt"`
	Inventory    string    `db:"inventory"`
	UnitGUID     string    `db:"unit_guid"`
	MessageID    string    `db:"message_id"`
	Text         string    `db:"text"`
	Context      string    `db:"context"`
	Class        string    `db:"class"`
	Level        int       `db:"level"`
	Area         string    `db:"area"`
	Addr         string    `db:"addr"`
	Block        string    `db:"block"`
	Type         string    `db:"type"`
	Bit          string    `db:"bit"`
	InvertBit    string    `db:"invert_bit"`
	ProcessedAt  time.Time `db:"processed_at"`
	ParsingError string    `db:"parsing_error"`
}

type ProcessedFile struct {
	ID        int64     `db:"id"`
	FileName  string    `db:"file_name"`
	Processed time.Time `db:"processed_at"`
}

type FileProcessingError struct {
	ID           int64     `db:"id"`
	FileName     string    `db:"file_name"`
	ErrorType    string    `db:"error_type"`
	ErrorMessage string    `db:"error_message"`
	ErrorLine    int       `db:"error_line"`
	ProcessedAt  time.Time `db:"processed_at"`
}
