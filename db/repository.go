package db

import (
	"database/sql"
	"log"
	"time"
)

type Repository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) *Repository {
	return &Repository{db: db}
}

func (r *Repository) SaveDeviceMessages(messages []DeviceMessage) error {
	tx, err := r.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	stmt, err := tx.Prepare(`
		INSERT INTO device_messages (
			number, mqtt, inventory, unit_guid, message_id, text, context, 
			class, level, area, addr, block, type, bit, invert_bit, 
			processed_at, parsing_error
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`)
	if err != nil {
		return err
	}
	defer stmt.Close()

	for _, msg := range messages {
		_, err := stmt.Exec(
			msg.Number, msg.MQTT, msg.Inventory, msg.UnitGUID, msg.MessageID,
			msg.Text, msg.Context, msg.Class, msg.Level, msg.Area, msg.Addr,
			msg.Block, msg.Type, msg.Bit, msg.InvertBit, msg.ProcessedAt,
			msg.ParsingError,
		)
		if err != nil {
			return err
		}
	}

	return tx.Commit()
}

func (r *Repository) SaveProcessedFile(fileName string) error {
	_, err := r.db.Exec(
		"INSERT INTO processed_files (file_name, processed_at) VALUES (?, ?)",
		fileName, time.Now(),
	)
	return err
}

func (r *Repository) SaveFileProcessingError(fileName, errorType, errorMessage string, errorLine int) error {
	_, err := r.db.Exec(
		"INSERT INTO file_processing_errors (file_name, error_type, error_message, error_line, processed_at) VALUES (?, ?, ?, ?, ?)",
		fileName, errorType, errorMessage, errorLine, time.Now(),
	)
	return err
}

func (r *Repository) IsFileProcessed(fileName string) (bool, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM processed_files WHERE file_name = ?",
		fileName,
	).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (r *Repository) GetProcessedFiles() ([]string, error) {
	rows, err := r.db.Query("SELECT file_name FROM processed_files")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var files []string
	for rows.Next() {
		var fileName string
		if err := rows.Scan(&fileName); err != nil {
			return nil, err
		}
		files = append(files, fileName)
	}
	return files, rows.Err()
}

func (r *Repository) GetFileErrors(fileName string) ([]FileProcessingError, error) {
	rows, err := r.db.Query(`
		SELECT id, file_name, error_type, error_message, error_line, processed_at
		FROM file_processing_errors
		WHERE file_name = ?
		ORDER BY processed_at DESC
	`, fileName)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var errors []FileProcessingError
	for rows.Next() {
		var errRec FileProcessingError
		if err := rows.Scan(
			&errRec.ID, &errRec.FileName, &errRec.ErrorType,
			&errRec.ErrorMessage, &errRec.ErrorLine, &errRec.ProcessedAt,
		); err != nil {
			return nil, err
		}
		errors = append(errors, errRec)
	}
	return errors, rows.Err()
}

func (r *Repository) GetDeviceMessagesByUnitGUID(unitGUID string, page, limit int) ([]DeviceMessage, error) {
	offset := (page - 1) * limit

	rows, err := r.db.Query(`
		SELECT id, number, mqtt, inventory, unit_guid, message_id, text, context,
		       class, level, area, addr, block, type, bit, invert_bit,
		       processed_at, parsing_error
		FROM device_messages
		WHERE unit_guid = ?
		ORDER BY id DESC
		LIMIT ? OFFSET ?
	`, unitGUID, limit, offset)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []DeviceMessage
	for rows.Next() {
		var msg DeviceMessage
		err := rows.Scan(
			&msg.ID, &msg.Number, &msg.MQTT, &msg.Inventory, &msg.UnitGUID,
			&msg.MessageID, &msg.Text, &msg.Context, &msg.Class, &msg.Level,
			&msg.Area, &msg.Addr, &msg.Block, &msg.Type, &msg.Bit, &msg.InvertBit,
			&msg.ProcessedAt, &msg.ParsingError,
		)
		if err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

func (r *Repository) GetDeviceErrorsByUnitGUID(unitGUID string) ([]DeviceMessage, error) {
	rows, err := r.db.Query(`
		SELECT id, number, mqtt, inventory, unit_guid, message_id, text, context,
		       class, level, area, addr, block, type, bit, invert_bit,
		       processed_at, parsing_error
		FROM device_messages
		WHERE unit_guid = ? AND parsing_error != ''
		ORDER BY processed_at DESC
	`, unitGUID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var messages []DeviceMessage
	for rows.Next() {
		var msg DeviceMessage
		if err := rows.Scan(
			&msg.ID, &msg.Number, &msg.MQTT, &msg.Inventory, &msg.UnitGUID,
			&msg.MessageID, &msg.Text, &msg.Context, &msg.Class, &msg.Level,
			&msg.Area, &msg.Addr, &msg.Block, &msg.Type, &msg.Bit, &msg.InvertBit,
			&msg.ProcessedAt, &msg.ParsingError,
		); err != nil {
			return nil, err
		}
		messages = append(messages, msg)
	}
	return messages, rows.Err()
}

func (r *Repository) GetTotalMessagesCount(unitGUID string) (int, error) {
	var count int
	err := r.db.QueryRow(
		"SELECT COUNT(*) FROM device_messages WHERE unit_guid = ?",
		unitGUID,
	).Scan(&count)
	return count, err
}

func (r *Repository) CreateTables() error {
	_, err := r.db.Exec(`
		CREATE TABLE IF NOT EXISTS processed_files (
			id INT AUTO_INCREMENT PRIMARY KEY,
			file_name VARCHAR(255) NOT NULL UNIQUE,
			processed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_file_name (file_name)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`)
	if err != nil {
		log.Printf("Error creating processed_files table: %v", err)
		return err
	}

	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS device_messages (
			id INT AUTO_INCREMENT PRIMARY KEY,
			number INT,
			mqtt VARCHAR(255),
			inventory VARCHAR(255),
			unit_guid VARCHAR(36) NOT NULL,
			message_id VARCHAR(255) NOT NULL,
			text TEXT NOT NULL,
			context VARCHAR(255),
			class VARCHAR(50),
			level INT,
			area VARCHAR(50),
			addr VARCHAR(255),
			block VARCHAR(255),
			type VARCHAR(50),
			bit VARCHAR(50),
			invert_bit VARCHAR(50),
			processed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			parsing_error TEXT,
			INDEX idx_unit_guid (unit_guid),
			INDEX idx_processed_at (processed_at),
			INDEX idx_message_id (message_id)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`)
	if err != nil {
		log.Printf("Error creating device_messages table: %v", err)
		return err
	}

	_, err = r.db.Exec(`
		CREATE TABLE IF NOT EXISTS file_processing_errors (
			id INT AUTO_INCREMENT PRIMARY KEY,
			file_name VARCHAR(255) NOT NULL,
			error_type VARCHAR(50) NOT NULL,
			error_message TEXT NOT NULL,
			error_line INT DEFAULT 0,
			processed_at DATETIME NOT NULL DEFAULT CURRENT_TIMESTAMP,
			INDEX idx_file_name (file_name),
			INDEX idx_processed_at (processed_at)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
	`)
	if err != nil {
		log.Printf("Error creating file_processing_errors table: %v", err)
		return err
	}

	return nil
}
