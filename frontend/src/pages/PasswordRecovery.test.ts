// @vitest-environment happy-dom
import { afterEach, describe, expect, it } from 'vitest';
import { session } from '../services/session';
import {
  address, alertText, click, close, control, field, fill, heading, open, pageText, queryField, serve,
} from '../test/browser';

afterEach(close);

describe('pedir o link', () => {
  async function ask(email: string) {
    // O servidor responde 202 com ou sem conta (backend/internal/server/password_test.go).
    const calls = serve({ '/auth/password/forgot': () => ({ status: 202 }) });
    await open('/forgot-password');
    await fill('E-mail', email);
    await click('Enviar link');
    expect(calls).toEqual([{ url: '/auth/password/forgot', body: { email } }]);
    return pageText()!.replace(email, '<e-mail>');
  }

  it('a resposta não revela se o e-mail tem conta', async () => {
    const registered = await ask('ana@example.com');
    expect(alertText()).toBe('Se houver uma conta com ana@example.com, o link chegará em instantes.');
    await close();
    expect(await ask('ninguem@example.com')).toBe(registered);
  });

  it('mostra o erro e mantém o e-mail quando o pedido é recusado', async () => {
    const error = 'Muitas tentativas. Aguarde alguns minutos e tente de novo';
    serve({ '/auth/password/forgot': () => ({ status: 429, data: { code: 'rate_limited', error } }) });
    await open('/forgot-password');
    await fill('E-mail', 'ana@example.com');
    await click('Enviar link');
    expect(alertText()).toBe(error);
    expect(field('E-mail').value).toBe('ana@example.com');
  });
});

describe('criar a senha nova', () => {
  const link = '/reset-password#token=link-de-teste';
  const strong = 'Nova@1234';
  const submit = () => control('Salvar senha') as HTMLButtonElement;

  async function choose(password: string, confirmation = password) {
    await fill('Nova senha', password);
    await fill('Repita a senha', confirmation);
  }

  it('sem token, avisa que o link está incompleto e não mostra o formulário', async () => {
    await open('/reset-password');
    expect(alertText()).toBe('Link incompleto. Abra o link do e-mail de novo ou peça outro.');
    expect(queryField('Nova senha')).toBeNull();
  });

  it('tira o token da barra de endereços', async () => {
    await open(link);
    expect(address()).toBe('/reset-password');
  });

  it.each([
    ['menos de 8 caracteres', 'Nov@123'],
    ['sem maiúscula', 'nova@1234'],
    ['sem minúscula', 'NOVA@1234'],
    ['sem número', 'Nova@nova'],
    ['sem símbolo', 'Nova12345'],
  ])('não deixa salvar senha fraca: %s', async (_, weak) => {
    await open(link);
    await choose(weak);
    expect(submit().disabled).toBe(true);
    await choose(strong);
    expect(submit().disabled).toBe(false);
  });

  it('avisa que as senhas são diferentes e não envia nada', async () => {
    const calls = serve({});
    await open(link);
    await choose(strong, 'Outra@1234');
    await click('Salvar senha');
    expect(alertText()).toBe('As senhas não são iguais.');
    expect(calls).toEqual([]);
  });

  it('link vencido: mostra o motivo, mantém a sessão e leva a pedir outro', async () => {
    const error = 'Link inválido ou expirado. Peça um novo';
    serve({ '/auth/password/reset': () => ({ status: 400, data: { code: 'invalid_reset_token', error } }) });
    session.save({ access_token: 'sessao-atual', refresh_token: 'renovacao-atual' });
    await open(link);
    await choose(strong);
    await click('Salvar senha');
    expect(alertText()).toBe(error);
    expect(session.access()).toBe('sessao-atual');
    await click('Pedir um novo link');
    expect(address()).toBe('/forgot-password');
    expect(heading()).toBe('Recuperar senha');
  });

  it('troca a senha, encerra a sessão deste navegador e leva ao login', async () => {
    const calls = serve({ '/auth/password/reset': () => ({ status: 204 }) });
    session.save({ access_token: 'sessao-antiga', refresh_token: 'renovacao-antiga' });
    await open(link);
    await choose(strong);
    await click('Salvar senha');
    expect(calls).toEqual([{ url: '/auth/password/reset', body: { token: 'link-de-teste', password: strong } }]);
    expect(heading()).toBe('Senha alterada');
    expect(session.access()).toBeNull();
    expect(session.refresh()).toBeNull();
    await click('Ir para o login');
    expect(address()).toBe('/login');
  });
});
