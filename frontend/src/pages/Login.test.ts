// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from 'vitest';
import { session } from '../services/session';
import { address, alertText, click, close, field, fill, heading, open, serve } from '../test/browser';

const tokens = { access_token: 'acesso-de-teste', refresh_token: 'renovacao-de-teste' };
const email = 'ana@example.com';
const password = 'Senha@123';

const checkPassword = (body: Record<string, string>) => body.password === password
  ? { status: 200, data: tokens }
  : { status: 401, data: { code: 'invalid_credentials', error: 'E-mail ou senha incorretos' } };

async function signIn(typed = password) {
  await fill('E-mail', email);
  await fill('Senha', typed);
  await click('Entrar');
}

afterEach(close);

describe('login com senha', () => {
  it('entra e abre o painel', async () => {
    const calls = serve({ '/auth/login': checkPassword });
    await open('/login');
    await signIn();
    expect(calls).toEqual([{ url: '/auth/login', body: { email, password } }]);
    expect(session.access()).toBe(tokens.access_token);
    expect(session.refresh()).toBe(tokens.refresh_token);
    expect(heading()).toBe('Área logada');
    expect(address()).toBe('/dashboard');
  });

  it('avisa a senha errada, mantém o e-mail e deixa tentar de novo', async () => {
    serve({ '/auth/login': checkPassword });
    await open('/login');
    await signIn('Errada@123');
    expect(alertText()).toBe('E-mail ou senha incorretos');
    expect(address()).toBe('/login');
    expect(session.access()).toBeNull();
    expect(field('E-mail').value).toBe(email);

    await fill('Senha', password);
    await click('Entrar');
    expect(address()).toBe('/dashboard');
  });

  it('avisa quando o servidor não responde', async () => {
    serve({ '/auth/login': () => 'offline' });
    await open('/login');
    await signIn();
    expect(alertText()).toBe('Não foi possível conectar ao servidor.');
    expect(session.access()).toBeNull();
  });
});

describe('volta para quem pediu o login', () => {
  const request = '/oauth/authorize?client_id=app-de-teste&state=abc&scope=openid%20email';

  it('devolve ao pedido do aplicativo, com todos os parâmetros', async () => {
    serve({ '/auth/login': checkPassword });
    await open(request);
    expect(heading()).toBe('Bem-vindo de volta');
    await signIn();
    expect(heading()).toBe('Área logada');
    expect(address()).toBe(request);
  });

  it.each(['https://mal.test/roubo', '//mal.test/roubo'])('não sai do site com next=%s', async (next) => {
    serve({ '/auth/login': checkPassword });
    await open(`/login?next=${encodeURIComponent(next)}`);
    await signIn();
    expect(address()).toBe('/dashboard');
  });
});

describe('verificação em duas etapas', () => {
  const request = '/oauth/authorize?client_id=app-de-teste&state=abc';
  const totp = '123456';
  const recovery = 'abcd-efgh-ijkl-mnop';

  async function reachCodeStep() {
    const calls = serve({
      '/auth/login': () => ({ status: 200, data: { mfa_required: true, mfa_token: 'etapa-de-teste' } }),
      '/auth/mfa/verify': ({ code }) => [totp, recovery].includes(code)
        ? { status: 200, data: tokens }
        : { status: 403, data: { code: 'invalid_code', error: 'Código inválido ou já utilizado' } },
    });
    await open(request);
    await signIn();
    return calls;
  }

  it('a senha certa sozinha não entra', async () => {
    await reachCodeStep();
    expect(heading()).toBe('Verificação em duas etapas');
    expect(session.access()).toBeNull();
  });

  it.each([['o código de 6 dígitos', totp], ['um código de recuperação', recovery]])('entra com %s', async (_, code) => {
    const calls = await reachCodeStep();
    await fill('Código', code);
    await click('Confirmar');
    expect(calls.at(-1)).toEqual({ url: '/auth/mfa/verify', body: { mfa_token: 'etapa-de-teste', code } });
    expect(session.access()).toBe(tokens.access_token);
    expect(address()).toBe(request);
  });

  it('avisa o código errado e continua na etapa', async () => {
    await reachCodeStep();
    await fill('Código', '000000');
    await click('Confirmar');
    expect(alertText()).toBe('Código inválido ou já utilizado');
    expect(heading()).toBe('Verificação em duas etapas');
    expect(session.access()).toBeNull();
  });

  it('voltar pede a senha de novo', async () => {
    await reachCodeStep();
    await click('Voltar');
    expect(heading()).toBe('Bem-vindo de volta');
    expect(field('E-mail').value).toBe(email);
    expect(field('Senha').value).toBe('');
  });
});
