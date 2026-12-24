package services

import (
	"context"
	"log"
	"regexp"
	"strings"
	"time"

	"sentinel-id/internal/push"

	"github.com/google/uuid"
)

var digits = regexp.MustCompile(`\d+`)

// deviceKey é o aparelho sem os números de versão: o navegador se atualiza e continua o mesmo aparelho.
func deviceKey(userAgent string) string {
	return digits.ReplaceAllString(userAgent, "#")
}

// deviceName é o nome legível, igual ao do site ("Chrome no Windows").
func deviceName(ua string) string {
	if strings.HasPrefix(ua, "SentinelGuard/") || strings.HasPrefix(ua, "Dart/") {
		return "App Sentinel Guard"
	}
	first := func(options [][2]string) string {
		for _, o := range options {
			if strings.Contains(ua, o[0]) {
				return o[1]
			}
		}
		return ""
	}
	browser := first([][2]string{{"Edg", "Edge"}, {"OPR/", "Opera"}, {"Firefox", "Firefox"}, {"FxiOS", "Firefox"},
		{"Chrome", "Chrome"}, {"CriOS", "Chrome"}, {"Safari", "Safari"}})
	system := first([][2]string{{"Android", "Android"}, {"iPhone", "iOS"}, {"iPad", "iOS"}, {"Windows", "Windows"},
		{"Macintosh", "macOS"}, {"Linux", "Linux"}})
	switch {
	case browser != "" && system != "":
		return browser + " no " + system
	case browser != "" || system != "":
		return browser + system
	}
	return "Aparelho desconhecido"
}

// approvedByPhone: o próprio celular de confiança liberou, então não tem o que avisar.
func approvedByPhone(action string) bool {
	return action == "LOGIN_QR_SUCCESS" || action == "LOGIN_PROMPT_SUCCESS"
}

// warnNewLogin avisa o celular de confiança quando a conta entra de um aparelho ou lugar que ela nunca usou.
// Roda depois de responder: o login não espera o Google.
func (s *Service) warnNewLogin(ctx context.Context, userID uuid.UUID, device, location string) {
	if s.Push == nil {
		return
	}
	token, err := s.Repo.Users.PushToken(ctx, userID)
	if err != nil {
		return // sem celular que recebe avisos
	}
	ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
	defer cancel()
	err = s.Push.Send(ctx, push.Message{Token: token, Title: "Novo acesso à sua conta",
		Body:    deviceName(device) + " · " + location + ". Foi você? Se não foi, abra o Sentinel e toque em Sair de todos.",
		Channel: "notices"}, noticeTTL)
	if err != nil {
		log.Printf("aviso de novo acesso não enviado: %v", err)
	}
}
