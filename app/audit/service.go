package audit

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"time"

	"github.com/skygenesisenterprise/github-enterprise/app/storage"
)

type AuditLog struct {
	ID             string            `json:"id"`
	EventType      string            `json:"event_type"`
	ResourceType   string            `json:"resource_type"`
	ResourceID     string            `json:"resource_id"`
	InstallationID int64             `json:"installation_id"`
	Action         string            `json:"action"`
	Status         string            `json:"status"`
	Message        string            `json:"message"`
	Metadata       map[string]string `json:"metadata"`
	CreatedAt      time.Time         `json:"created_at"`
}

type Service struct {
	db *storage.DB
}

func NewService(db *storage.DB) *Service {
	return &Service{db: db}
}

func (s *Service) LogEvent(eventType, resourceType, resourceID, action, status, message string, installationID int64, metadata map[string]string) error {
	query := `
		INSERT INTO audit_logs (event_type, resource_type, resource_id, installation_id, action, status, message, metadata, created_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
	`

	var metadataJSON []byte
	if metadata != nil {
		var err error
		metadataJSON, err = json.Marshal(metadata)
		if err != nil {
			return fmt.Errorf("failed to marshal metadata: %w", err)
		}
	}

	_, err := s.db.Exec(query, eventType, resourceType, resourceID, installationID, action, status, message, metadataJSON, time.Now())
	if err != nil {
		return fmt.Errorf("failed to insert audit log: %w", err)
	}

	return nil
}

func (s *Service) GetAuditLogs(limit int, offset int) ([]AuditLog, error) {
	query := `
		SELECT id, event_type, resource_type, resource_id, installation_id, action, status, message, metadata, created_at
		FROM audit_logs
		ORDER BY created_at DESC
		LIMIT $1 OFFSET $2
	`

	rows, err := s.db.Query(query, limit, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to query audit logs: %w", err)
	}
	defer rows.Close()

	var logs []AuditLog
	for rows.Next() {
		var log AuditLog
		var metadataJSON []byte
		var installationID sql.NullInt64

		err := rows.Scan(
			&log.ID,
			&log.EventType,
			&log.ResourceType,
			&log.ResourceID,
			&installationID,
			&log.Action,
			&log.Status,
			&log.Message,
			&metadataJSON,
			&log.CreatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan audit log row: %w", err)
		}

		if installationID.Valid {
			log.InstallationID = installationID.Int64
		}

		if metadataJSON != nil {
			if err := json.Unmarshal(metadataJSON, &log.Metadata); err != nil {
				return nil, fmt.Errorf("failed to unmarshal metadata: %w", err)
			}
		}

		logs = append(logs, log)
	}

	if err = rows.Err(); err != nil {
		return nil, fmt.Errorf("error iterating audit log rows: %w", err)
	}

	return logs, nil
}
