-- +migrate Up
CREATE TABLE wallet_transactions (
                              id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
                              from_wallet_id BIGINT UNSIGNED NULL,
                              to_wallet_id BIGINT UNSIGNED NOT NULL,
                              amount DECIMAL(18,2) NOT NULL,
                              type  TINYINT(1) NOT NULL,
                              status TINYINT(1) NOT NULL,
                              reference_id BIGINT UNSIGNED NULL,
                              reference_type TINYINT(1) NOT NULL,
                              description TEXT NULL,
                              payment_id BIGINT UNSIGNED NULL,
                              verification_code VARCHAR(10) NULL,
                              verified_at TIMESTAMP NULL,
                              metadata JSON NULL,
                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                              updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

                              INDEX idx_tx_to_wallet (to_wallet_id, created_at),
                              INDEX idx_tx_from_wallet (from_wallet_id, created_at),
                              INDEX idx_tx_payment (payment_id),
                              INDEX idx_tx_ref (reference_type, reference_id),
                              INDEX idx_tx_status_type (status, type),

                              FOREIGN KEY (from_wallet_id) REFERENCES wallet_wallets(id),
                              FOREIGN KEY (to_wallet_id) REFERENCES wallet_wallets(id),
                              FOREIGN KEY (payment_id) REFERENCES wallet_payments(id) ON DELETE SET NULL

)  ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- +migrate Down
DROP TABLE wallet_transactions;