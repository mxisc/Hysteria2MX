package panel

import (
	"context"
	"database/sql"
	"encoding/json"
	"strconv"
	"strings"
)

type auditService struct {
	db *sql.DB
}

func newAuditService(db *sql.DB) *auditService {
	return &auditService{db: db}
}

func resolveAuditNodeID(targetType string, targetID string, details map[string]any) int64 {
	if strings.TrimSpace(targetType) == "node" {
		if id, err := strconv.ParseInt(strings.TrimSpace(targetID), 10, 64); err == nil && id > 0 {
			return id
		}
	}
	if len(details) > 0 {
		if raw, ok := details["node_id"].(string); ok {
			if id, err := strconv.ParseInt(strings.TrimSpace(raw), 10, 64); err == nil && id > 0 {
				return id
			}
		}
		if id := int64Value(details["node_id"]); id > 0 {
			return id
		}
	}
	return 0
}

func (s *auditService) log(ctx context.Context, adminID int64, action string, targetType string, targetID string, details map[string]any, ip string) {
	if s == nil || s.db == nil {
		return
	}
	var detailsJSON any
	if len(details) > 0 {
		if data, err := json.Marshal(details); err == nil {
			detailsJSON = string(data)
		}
	}
	nodeID := resolveAuditNodeID(targetType, targetID, details)
	_, _ = s.db.ExecContext(ctx,
		`INSERT INTO audit_logs (admin_id, action, target_type, target_id, node_id, ip_address, details_json) VALUES (?, ?, ?, ?, ?, ?, ?)`,
		nullIfZero(adminID), action, targetType, nullIfEmpty(targetID), nullIfZero(nodeID), nullIfEmpty(ip), detailsJSON,
	)
}
