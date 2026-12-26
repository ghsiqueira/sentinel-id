package services

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"log"
	"net/http"
	"sentinel-id/internal/mail"
	"sentinel-id/internal/repositories"
	"sentinel-id/internal/security"
	"strings"
	"time"
)

//go:embed reset_email.html
var resetEmailHTML string

// html/template escapa o nome, que é escolhido pelo usuário.
var resetEmail = template.Must(template.New("reset").Parse(resetEmailHTML))

const resetTTL = 30 * time.Minute

var errWeakPassword = fail(http.StatusBadRequest, "weak_password", "A senha precisa de 8 caracteres, com maiúscula, minúscula, número e símbolo")

// ForgotPassword responde igual, e no mesmo tempo, exista ou não a conta.
func (s *Service) ForgotPassword(ctx context.Context, email string, c Client) error {
	email = strings.ToLower(strings.TrimSpace(email))
	if err := s.limit(ctx, "forgot-ip:"+c.IP, 10, time.Hour); err != nil {
		return err
	}
	if err := s.limit(ctx, "forgot:"+email, 3, time.Hour); err != nil {
		return err
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
		defer cancel()
		if err := s.sendReset(ctx, email, c); err != nil && !errors.Is(err, repositories.ErrNotFound) {
			log.Printf("recuperação de senha não enviada: %v", err)
		}
	}()
	return nil
}

func (s *Service) sendReset(ctx context.Context, email string, c Client) error {
	user, err := s.Repo.Users.ByEmail(ctx, email)
	if err != nil {
		return err
	}
	token := security.RandomToken()
	if err := s.Repo.PasswordResets.Save(ctx, user.ID, security.Hash(token), time.Now().Add(resetTTL)); err != nil {
		return err
	}
	s.audit(ctx, user.ID, "PASSWORD_RESET_REQUESTED", c, nil)

	// No fragmento (#), o token não chega aos logs de nenhum servidor web.
	link := s.WebURL + "/reset-password#token=" + token
	name := user.FullName
	if words := strings.Fields(name); len(words) > 0 {
		name = words[0]
	}
	var html strings.Builder
	if err := resetEmail.Execute(&html, map[string]string{"Name": name, "Link": link}); err != nil {
		return err
	}
	return s.Mailer.Send(ctx, mail.Message{
		To: user.Email, Subject: "Redefinir sua senha do Sentinel ID", HTML: html.String(),
		Text: fmt.Sprintf("Oi, %s!\n\nPara criar uma senha nova, abra o link abaixo. Ele vale por 30 minutos e funciona uma vez.\n\n%s\n\nSe não foi você que pediu, ignore este e-mail: sua senha continua a mesma.", name, link),
	})
}

func (s *Service) ResetPassword(ctx context.Context, token, password string, c Client) error {
	if err := s.limit(ctx, "reset-ip:"+c.IP, 20, time.Hour); err != nil {
		return err
	}
	if !security.IsPasswordStrong(password) {
		return errWeakPassword
	}
	hash, err := security.HashPassword(password)
	if err != nil {
		return err
	}
	userID, err := s.Repo.PasswordResets.Complete(ctx, security.Hash(token), hash)
	if err != nil {
		return orNotFound(err, fail(http.StatusBadRequest, "invalid_reset_token", "Link inválido ou expirado. Peça um novo"))
	}
	s.audit(ctx, userID, "PASSWORD_RESET", c, nil)
	s.disconnectAll(ctx, userID, c)
	return nil
}
