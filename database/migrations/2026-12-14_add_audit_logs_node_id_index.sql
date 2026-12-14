SET @has_audit_node_id := (
    SELECT COUNT(*)
    FROM information_schema.COLUMNS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'audit_logs'
      AND COLUMN_NAME = 'node_id'
);
SET @sql := IF(
    @has_audit_node_id = 0,
    'ALTER TABLE audit_logs ADD COLUMN node_id BIGINT UNSIGNED NULL AFTER target_id',
    'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE audit_logs
SET node_id = CASE
    WHEN target_type = 'node' AND target_id REGEXP '^[0-9]+$' AND CAST(target_id AS UNSIGNED) > 0
        THEN CAST(target_id AS UNSIGNED)
    WHEN JSON_UNQUOTE(JSON_EXTRACT(details_json, '$.node_id')) REGEXP '^[0-9]+$'
         AND CAST(JSON_UNQUOTE(JSON_EXTRACT(details_json, '$.node_id')) AS UNSIGNED) > 0
        THEN CAST(JSON_UNQUOTE(JSON_EXTRACT(details_json, '$.node_id')) AS UNSIGNED)
    ELSE NULL
END
WHERE node_id IS NULL
  AND (
    (target_type = 'node' AND target_id REGEXP '^[0-9]+$' AND CAST(target_id AS UNSIGNED) > 0)
    OR (
      JSON_UNQUOTE(JSON_EXTRACT(details_json, '$.node_id')) REGEXP '^[0-9]+$'
      AND CAST(JSON_UNQUOTE(JSON_EXTRACT(details_json, '$.node_id')) AS UNSIGNED) > 0
    )
  );

SET @has_audit_node_id_idx := (
    SELECT COUNT(*)
    FROM information_schema.STATISTICS
    WHERE TABLE_SCHEMA = DATABASE()
      AND TABLE_NAME = 'audit_logs'
      AND INDEX_NAME = 'idx_audit_logs_node_id_id'
);
SET @sql := IF(
    @has_audit_node_id_idx = 0,
    'ALTER TABLE audit_logs ADD INDEX idx_audit_logs_node_id_id (node_id, id)',
    'SELECT 1'
);
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
