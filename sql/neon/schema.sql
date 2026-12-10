-- Esquema do Hadezbox para o Neon. Pode rodar quantas vezes quiser: só cria o que falta.
-- Atualizado a cada mudança nos modelos (backend/models). Rode ANTES do arquivo de dados.
-- O backend também cria o que falta ao iniciar (AutoMigrate do GORM); este arquivo
-- existe para o Neon ficar pronto sem depender disso.

BEGIN;

CREATE TABLE IF NOT EXISTS users (
    id            bigserial PRIMARY KEY,
    username      varchar(20)  NOT NULL,
    email         varchar(254) NOT NULL,
    password_hash text         NOT NULL,
    created_at    timestamptz,
    updated_at    timestamptz
);
ALTER TABLE users ADD COLUMN IF NOT EXISTS display_name varchar(50)  NOT NULL DEFAULT '';
ALTER TABLE users ADD COLUMN IF NOT EXISTS bio          varchar(500) NOT NULL DEFAULT '';
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_username ON users (username);
CREATE UNIQUE INDEX IF NOT EXISTS idx_users_email ON users (email);

CREATE TABLE IF NOT EXISTS sessions (
    id         bigserial PRIMARY KEY,
    token_hash varchar(64) NOT NULL,
    user_id    bigint      NOT NULL,
    expires_at timestamptz NOT NULL,
    created_at timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_token_hash ON sessions (token_hash);
CREATE INDEX IF NOT EXISTS idx_sessions_user_id ON sessions (user_id);
CREATE INDEX IF NOT EXISTS idx_sessions_expires_at ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS diary_entries (
    id             bigserial PRIMARY KEY,
    user_id        bigint  NOT NULL,
    tmdb_id        bigint  NOT NULL,
    title          text    NOT NULL,
    original_title text,
    release_date   text,
    year           bigint,
    poster_path    text,
    backdrop_path  text,
    overview       text,
    director       text,
    genres         text,
    runtime        bigint,
    rating         numeric,
    liked          boolean NOT NULL DEFAULT false,
    review         text,
    watched_at     text    NOT NULL,
    created_at     timestamptz,
    updated_at     timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_diary_user_tmdb ON diary_entries (user_id, tmdb_id);
CREATE INDEX IF NOT EXISTS idx_diary_entries_watched_at ON diary_entries (watched_at);

-- Os 5 favoritos do perfil.
CREATE TABLE IF NOT EXISTS favorite_films (
    id           bigserial PRIMARY KEY,
    user_id      bigint       NOT NULL,
    "position"   bigint       NOT NULL,
    tmdb_id      bigint       NOT NULL,
    title        varchar(300) NOT NULL,
    release_date text,
    year         bigint,
    poster_path  text
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_favorite_user_position ON favorite_films (user_id, "position");

-- Preferência de época do sorteio (uma por pessoa).
CREATE TABLE IF NOT EXISTS pick_preferences (
    user_id     bigserial PRIMARY KEY,
    era         varchar(20) NOT NULL DEFAULT 'all',
    year_from   bigint,
    year_to     bigint,
    year_strict boolean     NOT NULL DEFAULT false,
    updated_at  timestamptz
);

-- Lista "Quero assistir" (desde 2026-12-09).
CREATE TABLE IF NOT EXISTS watchlist_items (
    id             bigserial PRIMARY KEY,
    user_id        bigint       NOT NULL,
    tmdb_id        bigint       NOT NULL,
    title          varchar(300) NOT NULL,
    original_title varchar(300) NOT NULL DEFAULT '',
    release_date   text         NOT NULL DEFAULT '',
    year           bigint,
    poster_path    text         NOT NULL DEFAULT '',
    created_at     timestamptz
);
CREATE UNIQUE INDEX IF NOT EXISTS idx_watchlist_user_tmdb ON watchlist_items (user_id, tmdb_id);
CREATE INDEX IF NOT EXISTS idx_watchlist_items_created_at ON watchlist_items (created_at);

COMMIT;
