-- +goose Up
-- +goose StatementBegin

CREATE TABLE users
(
    id           BIGSERIAL PRIMARY KEY,
    discord_iden VARCHAR(64)  NOT NULL UNIQUE,
    username     VARCHAR(255) NOT NULL,
    biller_name  VARCHAR(255) NOT NULL,
    picture_url  TEXT         NULL,
    created_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE servers
(
    id           BIGSERIAL PRIMARY KEY,
    discord_iden VARCHAR(64)  NOT NULL UNIQUE,
    name         VARCHAR(255) NOT NULL,
    icon_url     TEXT         NULL,
    owner_id     VARCHAR(64)  NULL,
    config       JSONB        NOT NULL,
    created_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE channels
(
    id           BIGSERIAL PRIMARY KEY,
    server_id    BIGINT REFERENCES servers (id) ON DELETE CASCADE NOT NULL,
    discord_iden VARCHAR(64)                                      NOT NULL UNIQUE,
    name         VARCHAR(255)                                     NOT NULL,
    channel_type VARCHAR(64)                                      NULL,
    config       JSONB                                            NOT NULL,
    created_at   TIMESTAMP                                        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP                                        NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE recurrings
(
    id         BIGSERIAL PRIMARY KEY,
    biller_id  BIGINT REFERENCES users (id) ON DELETE CASCADE   NOT NULL,
    server_id  BIGINT REFERENCES servers (id) ON DELETE CASCADE NOT NULL,
    name       VARCHAR(255)                                     NOT NULL,
    amount     DECIMAL(15, 2)                                   NOT NULL,
    config     JSONB                                            NOT NULL,
    created_at TIMESTAMP                                        NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP                                        NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE recurring_recipients
(
    id            BIGSERIAL PRIMARY KEY,
    recurring_id  BIGINT REFERENCES recurrings (id) ON DELETE CASCADE NOT NULL,
    recipient_id  BIGINT REFERENCES users (id) ON DELETE CASCADE      NOT NULL,
    amount        DECIMAL(15, 2)                                      NOT NULL,
    ended         BOOLEAN                                             NOT NULL DEFAULT FALSE,
    created_at    TIMESTAMP                                           NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at    TIMESTAMP                                           NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (recurring_id, recipient_id)
);

CREATE TABLE recurring_rounds
(
    id           BIGSERIAL PRIMARY KEY,
    recurring_id BIGINT REFERENCES recurrings (id) ON DELETE CASCADE NOT NULL,
    amount       DECIMAL(15, 2)                                      NOT NULL,
    cleared      BOOLEAN                                             NOT NULL DEFAULT FALSE,
    created_at   TIMESTAMP                                           NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP                                           NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE recurring_round_recipients
(
    id                  BIGSERIAL PRIMARY KEY,
    recurring_round_id  BIGINT REFERENCES recurring_rounds (id) ON DELETE CASCADE NOT NULL,
    recipient_id        BIGINT REFERENCES users (id) ON DELETE CASCADE            NOT NULL,
    amount              DECIMAL(15, 2)                                            NOT NULL,
    paid                BOOLEAN                                                   NOT NULL DEFAULT FALSE,
    created_at          TIMESTAMP                                                 NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at          TIMESTAMP                                                 NOT NULL DEFAULT CURRENT_TIMESTAMP,
    UNIQUE (recurring_round_id, recipient_id)
);

CREATE TABLE payments
(
    id           BIGSERIAL PRIMARY KEY,
    reference_no VARCHAR(255)                                   NOT NULL UNIQUE,
    user_id      BIGINT REFERENCES users (id) ON DELETE CASCADE NOT NULL,
    amount       DECIMAL(15, 2)                                 NOT NULL,
    status       VARCHAR(32)                                    NOT NULL CHECK (status IN ('pending', 'remaining', 'depleted')),
    created_at   TIMESTAMP                                      NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at   TIMESTAMP                                      NOT NULL DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE payment_usages
(
    id         BIGSERIAL PRIMARY KEY,
    payment_id BIGINT REFERENCES payments (id) ON DELETE CASCADE NOT NULL,
    tx_type    VARCHAR(32)                                       NOT NULL CHECK (tx_type = 'recurring'),
    tx_id      BIGINT                                            NOT NULL,
    amount     DECIMAL(15, 2)                                    NOT NULL,
    created_at TIMESTAMP                                         NOT NULL DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP                                         NOT NULL DEFAULT CURRENT_TIMESTAMP
);

-- * auto-update function for updated_at timestamps
CREATE OR REPLACE FUNCTION auto_updated_at()
    RETURNS TRIGGER AS
$$
BEGIN
    NEW.updated_at = CURRENT_TIMESTAMP;
    RETURN NEW;
END;
$$ LANGUAGE 'plpgsql';

-- * triggers to automatically update updated_at
CREATE TRIGGER auto_updated_at_users
    BEFORE UPDATE ON users FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_servers
    BEFORE UPDATE ON servers FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_channels
    BEFORE UPDATE ON channels FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_recurrings
    BEFORE UPDATE ON recurrings FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_recurring_recipients
    BEFORE UPDATE ON recurring_recipients FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_recurring_rounds
    BEFORE UPDATE ON recurring_rounds FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_recurring_round_recipients
    BEFORE UPDATE ON recurring_round_recipients FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_payments
    BEFORE UPDATE ON payments FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

CREATE TRIGGER auto_updated_at_payment_usages
    BEFORE UPDATE ON payment_usages FOR EACH ROW EXECUTE FUNCTION auto_updated_at();

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE payment_usages;
DROP TABLE payments;
DROP TABLE recurring_round_recipients;
DROP TABLE recurring_rounds;
DROP TABLE recurring_recipients;
DROP TABLE recurrings;
DROP TABLE channels;
DROP TABLE servers;
DROP TABLE users;
DROP FUNCTION auto_updated_at;
-- +goose StatementEnd