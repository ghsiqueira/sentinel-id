CREATE TABLE passkeys (
    id BYTEA PRIMARY KEY, -- escolhido pelo aparelho que guarda a passkey
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    credential JSONB NOT NULL, -- chave pública, contador e tipo do aparelho
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ
);
CREATE INDEX passkeys_user ON passkeys (user_id);

-- Desafio de um cadastro (com user_id) ou login (sem) em andamento, de uso único.
CREATE TABLE passkey_ceremonies (
    id UUID PRIMARY KEY,
    user_id UUID REFERENCES users(id) ON DELETE CASCADE,
    session JSONB NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL
);
