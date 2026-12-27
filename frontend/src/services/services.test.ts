import { describe, expect, it } from 'vitest';
import { describeDevice } from './device';
import { isStrongPassword } from './password';
import { safeNext } from './session';

describe('describeDevice', () => {
  const webkit = 'AppleWebKit/537.36 (KHTML, like Gecko)';
  it.each([
    [`Mozilla/5.0 (Windows NT 10.0; Win64; x64) ${webkit} Chrome/140.0 Safari/537.36 Edg/140.0`, 'Edge no Windows', false],
    [`Mozilla/5.0 (Linux; Android 15) ${webkit} Chrome/140.0 Mobile Safari/537.36`, 'Chrome no Android', true],
    ['Mozilla/5.0 (X11; Linux x86_64; rv:140.0) Gecko/20100101 Firefox/140.0', 'Firefox no Linux', false],
    ['SentinelGuard/1.0 (android)', 'App Sentinel Guard', true],
    ['', 'Dispositivo desconhecido', false],
  ])('%s', (ua, name, mobile) => {
    expect(describeDevice(ua)).toEqual({ name, mobile });
  });
});

describe('safeNext', () => {
  it('mantém caminhos internos com a query', () => {
    expect(safeNext('/oauth/authorize?client_id=a&state=b')).toBe('/oauth/authorize?client_id=a&state=b');
  });
  it.each([null, '', 'https://mal.test', '//mal.test/x', '/..//mal.test/x', '/\\mal.test', 'javascript:alert(1)'])('recusa %s', (next) => {
    expect(safeNext(next)).toBe('/dashboard');
  });
});

describe('isStrongPassword', () => {
  it.each([['Senha@123', true], ['Ébano@123', true], ['Coração@2026', true], ['Coração2026', false]])(
    '%s: a mesma resposta do servidor', (password, strong) => expect(isStrongPassword(password)).toBe(strong));
});
