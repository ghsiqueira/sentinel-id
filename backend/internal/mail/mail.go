// Package mail envia e-mails pela API HTTP do Brevo (hospedagens gratuitas costumam bloquear SMTP).
package mail

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"time"
)

type Mailer struct {
	URL    string
	APIKey string // vazio: o e-mail só aparece no log, para desenvolvimento
	From   string
}

type Message struct{ To, Subject, HTML, Text string }

type address struct {
	Name  string `json:"name,omitempty"`
	Email string `json:"email"`
}

var client = &http.Client{Timeout: 15 * time.Second}

func (m *Mailer) Send(ctx context.Context, msg Message) error {
	if m.APIKey == "" {
		log.Printf("BREVO_API_KEY vazia; e-mail não enviado. Para: %s | %s\n%s", msg.To, msg.Subject, msg.Text)
		return nil
	}
	payload, err := json.Marshal(map[string]any{
		"sender": address{"Sentinel ID", m.From}, "to": []address{{Email: msg.To}},
		"subject": msg.Subject, "htmlContent": msg.HTML, "textContent": msg.Text,
	})
	if err != nil {
		return err
	}
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, m.URL, bytes.NewReader(payload))
	if err != nil {
		return err
	}
	req.Header.Set("api-key", m.APIKey)
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode/100 != 2 {
		detail, _ := io.ReadAll(io.LimitReader(resp.Body, 500))
		return fmt.Errorf("brevo respondeu %d: %s", resp.StatusCode, detail)
	}
	return nil
}
