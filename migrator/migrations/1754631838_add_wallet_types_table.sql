-- +migrate Up
CREATE TABLE wallet_types (
                              id BIGINT UNSIGNED PRIMARY KEY AUTO_INCREMENT,
                              title VARCHAR(100) NOT NULL,
                              currency_code VARCHAR(10) NOT NULL UNIQUE, -- gold, crypto, rial
                              scale TINYINT UNSIGNED,
                              is_active BOOLEAN DEFAULT TRUE,
                              created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
)  ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_general_ci;

-- +migrate Down
DROP TABLE wallet_types;