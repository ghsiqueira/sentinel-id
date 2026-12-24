// Publica uma versão do Sentinel Guard: os celulares veem "Tem versão nova" e atualizam pelo app.
//
//	DATABASE_URL=... go run ./cmd/publish-guard ../sentinel_guard/build/app/outputs/flutter-apk/app-release.apk "O que mudou"
//
// A versão vem do pubspec.yaml do app e o número (depois do +) tem que ser maior que o publicado antes:
// o Android não instala uma versão por cima de outra mais nova.
package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"log"
	"net/url"
	"os"
	"regexp"
	"strconv"

	"sentinel-id/internal/database"
	"sentinel-id/internal/models"
	"sentinel-id/internal/repositories"
)

func main() {
	if len(os.Args) != 3 {
		log.Fatal("uso: publish-guard <arquivo.apk> \"o que mudou\"")
	}
	apk, err := os.ReadFile(os.Args[1])
	if err != nil {
		log.Fatal(err)
	}
	pubspec, err := os.ReadFile(env("PUBSPEC", "../sentinel_guard/pubspec.yaml"))
	if err != nil {
		log.Fatal(err)
	}
	found := regexp.MustCompile(`(?m)^version:\s*([\d.]+)\+(\d+)`).FindSubmatch(pubspec)
	if found == nil {
		log.Fatal("não achei a versão no pubspec.yaml")
	}
	code, _ := strconv.Atoi(string(found[2]))

	ctx := context.Background()
	db, err := database.Connect(ctx, plainURL(os.Getenv("DATABASE_URL")))
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()
	if err := database.Migrate(ctx, db); err != nil {
		log.Fatal(err)
	}
	repo := &repositories.GuardRepository{DB: db}
	if old, err := repo.Latest(ctx); err == nil && old.Code >= code {
		log.Fatalf("já existe a versão %d: aumente o número depois do + no pubspec.yaml", old.Code)
	}
	sum := sha256.Sum256(apk)
	release := models.GuardRelease{Code: code, Version: string(found[1]), Notes: os.Args[2], SHA256: hex.EncodeToString(sum[:]), Size: len(apk)}
	if err := repo.Publish(ctx, release, apk); err != nil {
		log.Fatal(err)
	}
	fmt.Printf("Publicada a %s (%d)\n", release.Version, code)
}

// plainURL tira o channel_binding do endereço do Neon, que o pgx não entende.
func plainURL(raw string) string {
	u, err := url.Parse(raw)
	if err != nil {
		return raw
	}
	q := u.Query()
	q.Del("channel_binding")
	u.RawQuery = q.Encode()
	return u.String()
}

func env(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
