-- +migrate Up
CREATE TABLE wallet_payment_logs (
                              id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
                              payment_id BIGINT UNSIGNED NOT NULL,
                              log_type ENUM('request','response','info','error') NOT NULL DEFAULT 'info',
                              message TEXT,
                              payload JSON NULL,
                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                              INDEX idx_pl_payment (payment_id),
                              FOREIGN KEY (payment_id) REFERENCES wallet_payments(id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- +migrate Down
DROP TABLE wallet_payment_logs;