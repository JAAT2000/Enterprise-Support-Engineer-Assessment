-- Verify rate limit counters
USE wikimedia_prod;
SELECT api_key, calls_made, rate_limit, is_valid, expires_at FROM api_keys;

-- Manually reset one key (for testing)
UPDATE api_keys SET calls_made = 0 WHERE api_key = 'key_ABC123';

-- Verify masked audit view exists and works
SHOW FULL TABLES WHERE TABLE_TYPE='VIEW';
SHOW CREATE VIEW masked_audit_logs\G

-- View data is masked
SELECT id, api_key, endpoint, response_code, response_time_ms, timestamp
FROM masked_audit_logs
ORDER BY timestamp DESC
LIMIT 10;

-- Permission adjustment for monitor
UPDATE users SET permission_level='write' WHERE id=2; -- for key_DEF456