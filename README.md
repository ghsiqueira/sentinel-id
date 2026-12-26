# Sentinel ID

Provedor de identidade com login sem senha: o celular assina a aprovação de cada acesso, e qualquer sessão pode ser derrubada na hora. Outros sistemas podem oferecer "Entrar com Sentinel ID" via OpenID Connect.

![Painel de dispositivos](docs/dashboard.png)

| Login por QR Code | Consentimento OpenID Connect |
|---|---|
| ![QR Code](docs/qr.png) | ![Consentimento](docs/consent.png) |

## O que faz

- **Login sem senha**, por QR Code ou aviso no celular, confirmado com biometria e assinado com Ed25519.
- **Passkeys**, com a digital, o rosto ou o PIN do aparelho, sem digitar nem o e-mail.
- **Senha + TOTP**, com códigos de recuperação, e nova senha por link no e-mail (via Brevo).
- **Sessões revogáveis na hora**, uma a uma ou todas de uma vez (*kill switch*).
- **Apps conectados**: veja em quais sites e apps você entrou e desconecte pelo site ou pelo celular. O aviso segue o OpenID Connect Back-Channel Logout: um `logout_token` assinado chega em `backchannel-logout`, ao lado do endereço de retorno do app (`/api/auth/callback` → `/api/auth/backchannel-logout`).
- **Provedor OpenID Connect**: authorization code com PKCE, ID tokens ES256, discovery e JWKS.
- **Histórico de segurança** de tudo o que acontece na conta.

## Arquitetura

| Parte | Tecnologia |
|---|---|
| [`backend/`](backend) | Go, Gin, PostgreSQL, Redis |
| [`frontend/`](frontend) | React, TypeScript, Tailwind, servido pela própria API |
| [`sentinel_guard/`](sentinel_guard) | Flutter (Android e iOS) |

```mermaid
sequenceDiagram
    participant N as Navegador
    participant A as API
    participant C as Celular
    N->>A: inicia login
    A-->>N: request_id + poll_token (secreto)
    N->>C: request_id (no QR Code)
    C->>A: busca dispositivo, local e desafio
    Note over C: pessoa confere e usa a biometria
    C->>A: assinatura Ed25519 do desafio
    N->>A: consulta com poll_token
    A-->>N: tokens da sessão (uma única vez)
```

## Como rodar

Requer Docker.

```bash
cp .env.example .env   # preencha DB_PASSWORD e JWT_SECRET
docker compose up -d --build
```

- Aplicação: http://localhost:3000
- Documentação da API: http://localhost:3000/swagger/index.html

As migrations rodam sozinhas quando a API sobe. Se a porta 8080 estiver ocupada, mude `PORT` no `.env`. O site e a API são o mesmo serviço.

### App no celular

Com o celular na mesma rede, use o IP do computador:

```bash
cd sentinel_guard
flutter run --dart-define=API_URL=http://192.168.0.10:8080/api
```

Sem `API_URL`, o app usa o endereço do emulador Android (`10.0.2.2:8080`). Versões *release* para Android só aceitam HTTPS.

### Colocar online de graça

O [`render.yaml`](render.yaml) descreve o serviço no Render; o Postgres fica no Neon.

1. No Neon, crie um projeto em *AWS US East (N. Virginia)* e copie o endereço de conexão.
2. No Render, escolha **New > Blueprint**, aponte para este repositório e preencha `DATABASE_URL`, `BREVO_API_KEY` e `MAIL_FROM`.
3. Compile o app com o endereço que o Render der: copie `sentinel_guard/app.env.example.json` para `app.env.json`, preencha e rode `flutter build apk --release --dart-define-from-file=app.env.json`.

Para avisos de login com o app fechado, crie um projeto no Firebase com um app Android `com.ghsiqueira.sentinelguard`. Os dados do `google-services.json` vão no `app.env.json`, e o JSON da conta de serviço vai na variável `FIREBASE_SERVICE_ACCOUNT` do Render.

No plano gratuito, o serviço dorme após 15 minutos sem uso e leva cerca de 1 minuto para acordar.

### Desenvolvimento

```bash
docker compose up -d postgres redis
cd backend && DB_HOST=localhost DB_PORT=5433 go run ./cmd/api
cd frontend && npm install && npm run dev
```

### Testes

```bash
cd backend && go test ./...            # unitários
cd frontend && npm run lint && npm test
cd sentinel_guard && flutter analyze && flutter test
```

Os testes de integração do backend rodam quando `TEST_DATABASE_URL` e `TEST_REDIS_ADDR` estão definidos. Cada teste cria o próprio schema, mas os contadores `rl:*` do Redis são apagados. O CI roda tudo.

## Integrar um sistema

1. Conecte o sistema com um clique (abaixo) e guarde o `client_id` e o `client_secret` que ele recebe.
2. Aponte sua biblioteca OpenID Connect para `http://localhost:3000` (discovery automático).
3. Use `response_type=code`, PKCE `S256` e os escopos `openid profile email`.

Só o dono do Sentinel (quem já tem aplicações) conecta aplicações. A tela **Aplicações** mostra as conectadas, troca o segredo e exclui.

### Conectar com um clique
Em vez de copiar a chave, o projeto pode pedir sozinho:

1. `POST /api/connect` com `name`, `description`, `redirect_uris` e `confidential`. A resposta traz `request` (guarde, é secreto), `approve_url` e `interval`.
2. O projeto mostra o `approve_url`. O dono abre, confere o endereço e aprova (o pedido vence em 10 minutos).
3. O projeto chama `POST /api/connect/poll` com `{"request": ...}` a cada `interval` segundos até receber `client_id` e `client_secret`. A chave sai uma vez só; recusado dá 403.

### Mandar aviso ao celular
Um app conectado (com servidor) manda um aviso ao **Sentinel Guard** do dono dele:
`POST /api/notify` com HTTP Basic (`client_id:client_secret`) e `{"title": "...", "body": "..."}`. Responde 204;
409 se o celular ainda não recebe avisos. Até 60 por hora por app. Só chega ao dono do app.

## Decisões de segurança

- **Senhas** com Argon2id; **refresh tokens**, códigos e segredos de aplicação só em hash; **segredo TOTP** cifrado com AES-GCM.
- **Refresh token de uso único.** Se um já trocado reaparece, a sessão é derrubada.
- **Aprovar exige a chave do celular.** Ter uma sessão aberta não basta, e trocar o celular pede a senha.
- **A passkey dispensa o segundo fator**, porque já exige o aparelho e a biometria ou o PIN. Cadastrar uma pede a senha, e cada desafio vale uma única resposta.
- **O QR não carrega o segredo que recebe a sessão**: fotografá-lo não serve para entrar.
- **Tentativas limitadas** por IP e conta, no Redis. `X-Forwarded-For` é ignorado; atrás de um proxy, `CLIENT_IP_HEADER` diz qual cabeçalho ele garante.
- **O login e a recuperação de senha não revelam** se um e-mail tem conta.
- **O link de recuperação** vale 30 minutos e um único uso, fica no banco só em hash, e usá-lo encerra todas as sessões. O segundo fator continua valendo.

### Limitações conhecidas

- Passkeys ficam presas ao domínio de `ISSUER_URL`: mudar de domínio exige cadastrá-las de novo, e elas não funcionam quando ele é um IP.
- Redefinir a senha não remove as passkeys; confira a lista na aba Segurança.
- O navegador guarda os tokens em `localStorage`, protegido por uma CSP restrita. Cookies `HttpOnly` seriam mais fortes contra XSS.
- A chave do celular fica no armazenamento seguro do sistema, mas é usada pelo app; não é uma chave presa ao hardware.
- Os avisos com o app fechado dependem do Firebase e só existem no Android.
- Não há confirmação de e-mail no cadastro.
- O cadastro informa quando o e-mail ou CPF já existe.
- TOTP depende do relógio do servidor. No Docker Desktop ele pode atrasar depois que o computador dorme; reiniciar o Docker resolve.
