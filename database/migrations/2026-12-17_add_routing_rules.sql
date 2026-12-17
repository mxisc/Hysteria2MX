CREATE TABLE IF NOT EXISTS routing_rules (
    id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
    scope ENUM('global', 'user') NOT NULL DEFAULT 'global',
    username VARCHAR(64) NOT NULL DEFAULT '',
    tier ENUM('force', 'normal') NOT NULL DEFAULT 'normal',
    match_type ENUM('DOMAIN', 'DOMAIN-SUFFIX', 'DOMAIN-KEYWORD', 'IP-CIDR', 'IP-CIDR6') NOT NULL DEFAULT 'DOMAIN-SUFFIX',
    pattern VARCHAR(255) NOT NULL,
    action ENUM('PROXY', 'DIRECT', 'REJECT') NOT NULL DEFAULT 'DIRECT',
    priority INT NOT NULL DEFAULT 100,
    enabled TINYINT(1) NOT NULL DEFAULT 1,
    note VARCHAR(255) NOT NULL DEFAULT '',
    created_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    UNIQUE KEY uniq_routing_rule_scope_match (scope, username, match_type, pattern),
    INDEX idx_routing_rules_lookup (scope, username, enabled, tier, priority, id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
