SET @has_agent_deploy_mode := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='deploy_mode' AND COLUMN_TYPE LIKE '%''agent''%');
SET @sql := IF(@has_agent_deploy_mode=0,'ALTER TABLE server_nodes MODIFY COLUMN deploy_mode ENUM(''ssh'', ''local'', ''agent'') NOT NULL DEFAULT ''ssh''','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_protocol_mode := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='protocol_mode');
SET @sql := IF(@has_protocol_mode=0,'ALTER TABLE server_nodes ADD COLUMN protocol_mode ENUM(''hysteria2'', ''vless_reality'', ''dual'') NOT NULL DEFAULT ''hysteria2'' AFTER deploy_mode','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_vless_listen_port := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='vless_listen_port');
SET @sql := IF(@has_vless_listen_port=0,'ALTER TABLE server_nodes ADD COLUMN vless_listen_port INT NOT NULL DEFAULT 443 AFTER port_hop_interval_seconds','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_vless_service_name := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='vless_service_name');
SET @sql := IF(@has_vless_service_name=0,'ALTER TABLE server_nodes ADD COLUMN vless_service_name VARCHAR(128) NOT NULL DEFAULT ''xray'' AFTER vless_listen_port','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_vless_config_path := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='vless_config_path');
SET @sql := IF(@has_vless_config_path=0,'ALTER TABLE server_nodes ADD COLUMN vless_config_path VARCHAR(255) NOT NULL DEFAULT ''/usr/local/etc/xray/config.json'' AFTER vless_service_name','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_vless_api_listen := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='vless_api_listen');
SET @sql := IF(@has_vless_api_listen=0,'ALTER TABLE server_nodes ADD COLUMN vless_api_listen VARCHAR(64) NOT NULL DEFAULT ''127.0.0.1:10085'' AFTER vless_config_path','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_dest := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_dest');
SET @sql := IF(@has_reality_dest=0,'ALTER TABLE server_nodes ADD COLUMN reality_dest VARCHAR(255) NOT NULL DEFAULT ''www.microsoft.com:443'' AFTER vless_api_listen','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_server_names := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_server_names');
SET @sql := IF(@has_reality_server_names=0,'ALTER TABLE server_nodes ADD COLUMN reality_server_names VARCHAR(512) NOT NULL DEFAULT ''www.microsoft.com'' AFTER reality_dest','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_private_key := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_private_key');
SET @sql := IF(@has_reality_private_key=0,'ALTER TABLE server_nodes ADD COLUMN reality_private_key TEXT NULL AFTER reality_server_names','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_public_key := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_public_key');
SET @sql := IF(@has_reality_public_key=0,'ALTER TABLE server_nodes ADD COLUMN reality_public_key VARCHAR(128) NOT NULL DEFAULT '''' AFTER reality_private_key','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_short_ids := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_short_ids');
SET @sql := IF(@has_reality_short_ids=0,'ALTER TABLE server_nodes ADD COLUMN reality_short_ids VARCHAR(255) NOT NULL DEFAULT '''' AFTER reality_public_key','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_fingerprint := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_fingerprint');
SET @sql := IF(@has_reality_fingerprint=0,'ALTER TABLE server_nodes ADD COLUMN reality_fingerprint VARCHAR(64) NOT NULL DEFAULT ''chrome'' AFTER reality_short_ids','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_flow := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_flow');
SET @sql := IF(@has_reality_flow=0,'ALTER TABLE server_nodes ADD COLUMN reality_flow VARCHAR(64) NOT NULL DEFAULT ''xtls-rprx-vision'' AFTER reality_fingerprint','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_reality_xver := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='server_nodes' AND COLUMN_NAME='reality_xver');
SET @sql := IF(@has_reality_xver=0,'ALTER TABLE server_nodes ADD COLUMN reality_xver TINYINT UNSIGNED NOT NULL DEFAULT 0 AFTER reality_flow','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

SET @has_vless_uuid := (SELECT COUNT(*) FROM information_schema.COLUMNS WHERE TABLE_SCHEMA=DATABASE() AND TABLE_NAME='hysteria_users' AND COLUMN_NAME='vless_uuid');
SET @sql := IF(@has_vless_uuid=0,'ALTER TABLE hysteria_users ADD COLUMN vless_uuid VARCHAR(36) NOT NULL DEFAULT '''' AFTER auth_password','SELECT 1');
PREPARE stmt FROM @sql;
EXECUTE stmt;
DEALLOCATE PREPARE stmt;

UPDATE hysteria_users SET vless_uuid = LOWER(UUID()) WHERE vless_uuid = '' OR vless_uuid IS NULL;
