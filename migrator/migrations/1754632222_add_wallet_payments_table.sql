-- +migrate Up
CREATE TABLE wallet_payments (
                          id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
                          user_id BIGINT UNSIGNED NOT NULL,
                          wallet_id BIGINT UNSIGNED NOT NULL,
                          reference_id BIGINT UNSIGNED NULL,
                          reference_type TINYINT(1) NOT NULL,
                          amount DECIMAL(18,2) NOT NULL,
                          gateway TINYINT(1) NOT NULL, -- zarinpal, sep, tara
                          status  TINYINT(1) NOT NULL DEFAULT 1,
                          authority VARCHAR(100) NULL,
                          gateway_ref VARCHAR(64) NULL,
                          credential VARCHAR(255) NULL,
                          callback_url VARCHAR(500) NULL,
                          idempotency_key VARCHAR(500) NULL,
                          metadata JSON NULL,
                          paid_at TIMESTAMP NULL,
                          is_token_used BOOLEAN NOT NULL DEFAULT FALSE,
                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                          updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

                          UNIQUE KEY uq_gateway_authority (gateway, authority),
                          UNIQUE KEY uq_idempotency (idempotency_key),
                          INDEX idx_payments_gateway_ref (gateway_ref),
                          INDEX idx_pay_user (user_id),
                          INDEX idx_pay_wallet (wallet_id),
                          INDEX idx_pay_status_created (status, created_at),
    
                          FOREIGN KEY (wallet_id) REFERENCES wallet_wallets(id),
                          FOREIGN KEY (user_id) REFERENCES user_users(id)
)  ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- +migrate Down
DROP TABLE wallet_payments;