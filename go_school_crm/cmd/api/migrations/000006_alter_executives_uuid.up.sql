DROP TABLE IF EXISTS executives;

CREATE TABLE executives (
    id                      CHAR(36)     NOT NULL DEFAULT (UUID()),
    first_name              VARCHAR(100) NOT NULL,
    last_name               VARCHAR(100) NOT NULL,
    email                   VARCHAR(255) NOT NULL UNIQUE,
    username                VARCHAR(100) NOT NULL UNIQUE,
    password                VARCHAR(255) NOT NULL,
    inactive_status         BOOLEAN    NOT NULL DEFAULT FALSE,
    role                    VARCHAR(50)  NOT NULL,
    password_changed_at     DATETIME     NULL,
    password_reset_code     VARCHAR(255) NULL,
    password_code_expires_at DATETIME    NULL,
    user_created_at         DATETIME     NULL,
    age                     INT,
    created_at              DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at              DATETIME     NOT NULL DEFAULT CURRENT_TIMESTAMP ON UPDATE CURRENT_TIMESTAMP,
    PRIMARY KEY (id),
    INDEX idx_executives_email (email),
    INDEX idx_executives_username (username)
);
