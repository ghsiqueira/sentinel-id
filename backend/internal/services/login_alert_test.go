package services

import "testing"

func TestAparelhoSemVersao(t *testing.T) {
	old := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/120.0.0.0 Safari/537.36"
	updated := "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 Chrome/131.0.6778.86 Safari/537.36"
	if deviceKey(old) != deviceKey(updated) {
		t.Error("o navegador atualizado virou outro aparelho")
	}
	for ua, want := range map[string]string{
		old: "Chrome no Windows",
		"Mozilla/5.0 (Linux; Android 15) AppleWebKit/537.36 Chrome/131 Mobile Safari/537.36":      "Chrome no Android",
		"Mozilla/5.0 (iPhone; CPU iPhone OS 18_1 like Mac OS X) Version/18.1 Mobile Safari/604.1": "Safari no iOS",
		"SentinelGuard/1.0 (android)": "App Sentinel Guard",
		"curl/8.0":                    "Aparelho desconhecido",
	} {
		if got := deviceName(ua); got != want {
			t.Errorf("%q: %q, esperado %q", ua, got, want)
		}
	}
}
