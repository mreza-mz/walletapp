-- +migrate Up
CREATE TABLE wallet_wallets (
                         id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
                         user_id BIGINT UNSIGNED NOT NULL,
                         wallet_type_id BIGINT UNSIGNED NOT NULL,
                         balance DECIMAL(36,18) NOT NULL DEFAULT 0,
                         is_active BOOLEAN DEFAULT TRUE,
                         created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                         updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,

                         UNIQUE KEY uq_user_wallet (user_id, wallet_type_id),
                         INDEX idx_wallet_user (user_id),

                         FOREIGN KEY (wallet_type_id) REFERENCES wallet_types(id),
                         FOREIGN KEY (user_id) REFERENCES user_users(id)
)  ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- +migrate Down
DROP TABLE wallet_wallets;