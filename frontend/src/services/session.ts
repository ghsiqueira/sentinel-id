export interface TokenPair {
  access_token: string;
  refresh_token: string;
}

export const session = {
  access: () => localStorage.getItem('token'),
  refresh: () => localStorage.getItem('refresh_token'),
  save(tokens: TokenPair) {
    localStorage.setItem('token', tokens.access_token);
    localStorage.setItem('refresh_token', tokens.refresh_token);
  },
  clear() {
    localStorage.removeItem('token');
    localStorage.removeItem('refresh_token');
  },
};

/** Só aceita caminhos internos: impede que ?next= leve a outro site após o login. */
export function safeNext(next: string | null): string {
  if (!next) return '/dashboard';
  const url = new URL(next, 'http://internal.invalid');
  const internal = next.startsWith('/') && url.origin === 'http://internal.invalid'
    && !url.pathname.startsWith('//'); // "/..//outro.site" vira "//outro.site"
  return internal ? url.pathname + url.search : '/dashboard';
}

export function loginPath(location: { pathname: string; search: string }): string {
  return `/login?next=${encodeURIComponent(location.pathname + location.search)}`;
}
