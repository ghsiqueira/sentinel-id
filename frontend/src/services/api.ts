import axios, { type InternalAxiosRequestConfig } from 'axios';
import { loginPath, session, type TokenPair } from './session';

const baseURL = import.meta.env.VITE_API_URL ?? '/api';
const api = axios.create({ baseURL });

api.interceptors.request.use((config) => {
  const token = session.access();
  if (token) config.headers.Authorization = `Bearer ${token}`;
  return config;
});

async function renew(failedAuthorization: unknown): Promise<string | null> {
  const current = session.access();
  // Outra requisição (ou outra aba) já renovou enquanto esta esperava.
  if (current && `Bearer ${current}` !== failedAuthorization) return current;
  const refresh_token = session.refresh();
  if (!refresh_token) return null;
  const { data } = await axios.post<TokenPair>(`${baseURL}/auth/refresh`, { refresh_token });
  session.save(data);
  return data.access_token;
}

// O refresh token é de uso único: duas renovações ao mesmo tempo derrubariam a sessão.
// Web Locks serializa entre abas; sem ele (HTTP fora de localhost), só dentro da aba.
let queue: Promise<unknown> = Promise.resolve();
function exclusive<T>(task: () => Promise<T>): Promise<T> {
  if (navigator.locks) return navigator.locks.request('sentinel-refresh', task) as Promise<T>;
  const result = queue.then(task, task);
  queue = result.catch(() => undefined);
  return result;
}

api.interceptors.response.use(undefined, async (error: unknown) => {
  if (!axios.isAxiosError(error) || error.response?.status !== 401 || !error.config) throw error;
  const config = error.config as InternalAxiosRequestConfig & { retried?: boolean };
  if (config.url?.startsWith('/auth/') || config.retried) throw error;

  let token: string | null;
  try {
    token = await exclusive(() => renew(config.headers.Authorization));
  } catch (renewError) {
    // Falha de rede não encerra a sessão; só a recusa do servidor.
    if (!axios.isAxiosError(renewError) || renewError.response?.status !== 401) throw renewError;
    token = null;
  }
  if (!token) {
    session.clear();
    window.location.assign(loginPath(window.location));
    throw error;
  }
  config.retried = true;
  return api(config);
});

export async function logout() {
  const refresh_token = session.refresh();
  session.clear();
  if (refresh_token) {
    await api.post('/auth/logout', { refresh_token }).catch(() => undefined);
  }
}

export function errorMessage(error: unknown, fallback = 'Não foi possível conectar ao servidor.'): string {
  return (axios.isAxiosError(error) && error.response?.data?.error) || fallback;
}

export default api;
