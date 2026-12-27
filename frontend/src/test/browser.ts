import { act, createElement } from 'react';
import { createRoot, type Root } from 'react-dom/client';
import { BrowserRouter, Route, Routes } from 'react-router-dom';
import { AxiosError, type InternalAxiosRequestConfig } from 'axios';
import api from '../services/api';
import RequireAuth from '../components/RequireAuth';
import Login from '../pages/Login';
import ForgotPassword from '../pages/ForgotPassword';
import ResetPassword from '../pages/ResetPassword';

type Reply = { status: number; data?: unknown } | 'offline';
type Call = { url: string; body: unknown };

let root: Root | undefined;

/** Responde no lugar da API e anota as chamadas. Nada sai para a rede: rota sem resposta combinada vira erro. */
export function serve(routes: Record<string, (body: Record<string, string>) => Reply>): Call[] {
  const calls: Call[] = [];
  api.defaults.adapter = async (config: InternalAxiosRequestConfig) => {
    const url = config.url ?? '';
    const body = JSON.parse(config.data ?? '{}');
    calls.push({ url, body });
    if (!routes[url]) throw new Error(`Chamada inesperada: ${url}`);
    const reply = routes[url](body);
    if (reply === 'offline') throw new AxiosError('Network Error', AxiosError.ERR_NETWORK, config);
    const response = { ...reply, data: reply.data, statusText: '', headers: {}, config };
    if (reply.status >= 400) throw new AxiosError('Recusado', AxiosError.ERR_BAD_REQUEST, config, undefined, response);
    return response;
  };
  return calls;
}

serve({});

/** Abre um endereço do site. O que não é login nem recuperação fica atrás do RequireAuth, como no App. */
export async function open(path: string) {
  (globalThis as { IS_REACT_ACT_ENVIRONMENT?: boolean }).IS_REACT_ACT_ENVIRONMENT = true;
  window.history.replaceState(null, '', path);
  const container = document.body.appendChild(document.createElement('div'));
  root = createRoot(container);
  await act(async () => root!.render(
    createElement(BrowserRouter, null, createElement(Routes, null,
      createElement(Route, { path: '/login', element: createElement(Login) }),
      createElement(Route, { path: '/forgot-password', element: createElement(ForgotPassword) }),
      createElement(Route, { path: '/reset-password', element: createElement(ResetPassword) }),
      createElement(Route, { element: createElement(RequireAuth) },
        createElement(Route, { path: '*', element: createElement('h1', null, 'Área logada') })),
    )),
  ));
}

export async function close() {
  await act(async () => root?.unmount());
  root = undefined;
  document.body.innerHTML = '';
  localStorage.clear();
}

export const address = () => window.location.pathname + window.location.search + window.location.hash;
export const heading = () => document.querySelector('h1')?.textContent;
export const alertText = () => document.querySelector('[role=alert]')?.textContent;
export const pageText = () => document.body.textContent;

export function queryField(label: string): HTMLInputElement | null {
  const found = [...document.querySelectorAll('label')].find((el) => el.querySelector('span')?.textContent === label);
  return found?.querySelector('input') ?? null;
}

export function field(label: string): HTMLInputElement {
  const input = queryField(label);
  if (!input) throw new Error(`Campo não encontrado: ${label}`);
  return input;
}

export function control(text: string): HTMLButtonElement | HTMLAnchorElement {
  const found = [...document.querySelectorAll<HTMLButtonElement | HTMLAnchorElement>('button, a')]
    .find((el) => el.textContent?.trim() === text);
  if (!found) throw new Error(`Botão ou link não encontrado: ${text}`);
  return found;
}

export async function fill(label: string, value: string) {
  const input = field(label);
  // O setter do próprio elemento é o que faz o React perceber a mudança.
  const setValue = Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value')!.set!;
  await act(async () => {
    setValue.call(input, value);
    input.dispatchEvent(new Event('input', { bubbles: true }));
  });
}

export async function click(text: string) {
  await act(async () => {
    control(text).click();
    // Espera a resposta combinada em serve() chegar à tela.
    await new Promise((resolve) => setTimeout(resolve, 0));
  });
}
