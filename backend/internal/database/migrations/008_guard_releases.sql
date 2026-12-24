-- A versão mais nova do app Sentinel Guard, para o celular se atualizar sem cabo.
-- Só a última fica guardada (quem publica apaga as antigas). O backup leva só a estrutura.
CREATE TABLE IF NOT EXISTS guard_releases (
    code INTEGER PRIMARY KEY,
    version TEXT NOT NULL,
    notes TEXT NOT NULL DEFAULT '',
    sha256 TEXT NOT NULL,
    size INTEGER NOT NULL,
    apk BYTEA NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
