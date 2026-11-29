SET @has_port_hop_enabled := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='port_hop_enabled');
SET @sql := IF(@has_port_hop_enabled=0,'ALTER TABLE server_nodes ADD COLUMN port_hop_enabled TINYINT(1) NOT NULL DEFAULT 0 AFTER listen_port','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_port_hop_range := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='port_hop_range');
SET @sql := IF(@has_port_hop_range=0,'ALTER TABLE server_nodes ADD COLUMN port_hop_range VARCHAR(64) NOT NULL DEFAULT '''' AFTER port_hop_enabled','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_port_hop_interval := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='port_hop_interval_seconds');
SET @sql := IF(@has_port_hop_interval=0,'ALTER TABLE server_nodes ADD COLUMN port_hop_interval_seconds INT NOT NULL DEFAULT 30 AFTER port_hop_range','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_udp_buffer_mb := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='udp_buffer_mb');
SET @sql := IF(@has_udp_buffer_mb=0,'ALTER TABLE server_nodes ADD COLUMN udp_buffer_mb INT NOT NULL DEFAULT 0 AFTER bandwidth_down_mbps','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_watchdog_interval := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='watchdog_interval_seconds');
SET @sql := IF(@has_watchdog_interval=0,'ALTER TABLE server_nodes ADD COLUMN watchdog_interval_seconds INT NOT NULL DEFAULT 30 AFTER agent_task_poll_interval_seconds','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;
