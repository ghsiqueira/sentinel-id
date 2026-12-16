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
	DatabaseURL     string
	RedisURL        string
	JWTSecret       string
	Port            string
	IssuerURL       string
	WebDir          string
	ClientIPHeader  string
	GeoIPEnabled    bool
	BrevoURL        string
	BrevoAPIKey     string
	MailFrom        string
	FCMURL          string
	FirebaseAccount string
}

func env(key, fallback string) string {
	if v := strings.TrimSpace(os.Getenv(key)); v != "" {
		return v
	}
	return fallback
}

// databaseURL troca o channel_binding do Neon, que o pgx não conhece, pela verificação
// do certificado: as duas opções impedem que alguém se passe pelo banco.
func databaseURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil || !u.Query().Has("channel_binding") {
		return raw
	}
	q := u.Query()
	q.Del("channel_binding")
	q.Set("sslmode", "verify-full")
	u.RawQuery = q.Encode()
	return u.String()
}

func Load() (Config, error) {
	// Variáveis já definidas no ambiente têm prioridade sobre os arquivos.
	for _, file := range []string{".env", "../.env"} {
		_ = godotenv.Load(file)
	}

	cfg := Config{
		RedisURL:  env("REDIS_URL", "redis://"+net.JoinHostPort(env("REDIS_HOST", "localhost"), env("REDIS_PORT", "6379"))),
		JWTSecret: env("JWT_SECRET", ""),
		Port:      env("PORT", "8080"),
		IssuerURL: strings.TrimRight(env("ISSUER_URL", env("RENDER_EXTERNAL_URL", "http://localhost:3000")), "/"),
		WebDir:    env("WEB_DIR", ""),
		// Só defina atrás de um proxy que sempre sobrescreve este cabeçalho.
		ClientIPHeader:  env("CLIENT_IP_HEADER", ""),
		GeoIPEnabled:    env("GEOIP_ENABLED", "true") == "true",
		BrevoURL:        env("BREVO_URL", "https://api.brevo.com/v3/smtp/email"),
		BrevoAPIKey:     env("BREVO_API_KEY", ""),
		MailFrom:        env("MAIL_FROM", ""),
		FCMURL:          env("FCM_URL", "https://fcm.googleapis.com"),
		FirebaseAccount: env("FIREBASE_SERVICE_ACCOUNT", ""),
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
		cfg.DatabaseURL = databaseURL(env("DATABASE_URL", ""))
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
