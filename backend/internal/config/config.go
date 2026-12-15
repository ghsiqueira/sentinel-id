package config

import (
	"errors"
	"log"
	"net"
	"net/url"
	"os"
	"strings"

	"github.com/joho/godotenv"
)

type Config struct {
	DatabaseURL    string
	RedisAddr      string
	JWTSecret      string
	Port           string
	IssuerURL      string
	OIDCKeyFile    string
	TrustedProxies []string
	GeoIPEnabled   bool
	BrevoURL       string
	BrevoAPIKey    string
	MailFrom       string
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

func Load() (Config, error) {
	// Variáveis já definidas no ambiente têm prioridade sobre os arquivos.
	for _, file := range []string{".env", "../.env"} {
		_ = godotenv.Load(file)
	}

	cfg := Config{
		RedisAddr:    net.JoinHostPort(env("REDIS_HOST", "localhost"), env("REDIS_PORT", "6379")),
		JWTSecret:    env("JWT_SECRET", ""),
		Port:         env("PORT", "8080"),
		IssuerURL:    strings.TrimRight(env("ISSUER_URL", "http://localhost:3000"), "/"),
		OIDCKeyFile:  env("OIDC_PRIVATE_KEY_FILE", ""),
		GeoIPEnabled: env("GEOIP_ENABLED", "true") == "true",
		BrevoURL:     env("BREVO_URL", "https://api.brevo.com/v3/smtp/email"),
		BrevoAPIKey:  env("BREVO_API_KEY", ""),
		MailFrom:     env("MAIL_FROM", ""),
	}

	if host := env("DB_HOST", ""); host != "" {
		cfg.DatabaseURL = (&url.URL{
			Scheme:   "postgres",
			User:     url.UserPassword(env("DB_USER", ""), os.Getenv("DB_PASSWORD")),
			Host:     net.JoinHostPort(host, env("DB_PORT", "5432")),
			Path:     env("DB_NAME", ""),
			RawQuery: "sslmode=" + env("DB_SSLMODE", "disable"),
		}).String()
	} else {
		cfg.DatabaseURL = env("DATABASE_URL", "")
	}

	for p := range strings.SplitSeq(env("TRUSTED_PROXIES", ""), ",") {
		if p = strings.TrimSpace(p); p != "" {
			cfg.TrustedProxies = append(cfg.TrustedProxies, p)
		}
	}

	if cfg.DatabaseURL == "" {
		return cfg, errors.New("defina DB_HOST (com DB_USER, DB_PASSWORD e DB_NAME) ou DATABASE_URL")
	}
	if cfg.JWTSecret == "" {
		return cfg, errors.New("JWT_SECRET é obrigatório")
	}
	if cfg.BrevoAPIKey != "" && cfg.MailFrom == "" {
		return cfg, errors.New("MAIL_FROM é obrigatório quando BREVO_API_KEY está definida")
	}
	if len(cfg.JWTSecret) < 32 {
		log.Println("AVISO: JWT_SECRET tem menos de 32 caracteres; use um valor aleatório maior")
	}
	return cfg, nil
}
