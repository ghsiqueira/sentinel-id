-- Conectar app com um clique: o projeto pede, o dono aprova e o projeto recebe a chave sozinho.
CREATE TABLE connect_requests (
    id UUID PRIMARY KEY,
    poll_hash BYTEA UNIQUE NOT NULL, -- só quem pediu conhece o token que busca a chave
    code TEXT UNIQUE NOT NULL,       -- curto, vai no link que o dono abre
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    redirect_uris TEXT[] NOT NULL,
    confidential BOOLEAN NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'approved', 'denied')),
    application_id UUID REFERENCES applications(id) ON DELETE CASCADE,
    expires_at TIMESTAMPTZ NOT NULL
);
