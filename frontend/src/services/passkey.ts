import {
  browserSupportsWebAuthn, startAuthentication, startRegistration,
  type PublicKeyCredentialCreationOptionsJSON, type PublicKeyCredentialRequestOptionsJSON,
} from '@simplewebauthn/browser';
import { isAxiosError } from 'axios';
import api, { errorMessage } from './api';
import type { TokenPair } from './session';

interface Ceremony<Options> {
  ceremony_id: string;
  options: Options;
}

export const passkeysSupported = browserSupportsWebAuthn();

export async function loginWithPasskey(): Promise<TokenPair> {
  const { data } = await api.post<Ceremony<PublicKeyCredentialRequestOptionsJSON>>('/auth/passkey/init');
  const credential = await startAuthentication({ optionsJSON: data.options });
  return (await api.post<TokenPair>('/auth/passkey/login', { ceremony_id: data.ceremony_id, credential })).data;
}

export async function addPasskey(name: string, password: string) {
  const { data } = await api.post<Ceremony<PublicKeyCredentialCreationOptionsJSON>>('/users/passkeys/init', { password });
  const credential = await startRegistration({ optionsJSON: data.options });
  await api.post('/users/passkeys', { ceremony_id: data.ceremony_id, name, credential });
}

/** Cancelar e não ter passkey chegam iguais: o navegador não diz qual foi, por privacidade. */
export function passkeyError(error: unknown): string {
  const name = error instanceof Error ? error.name : '';
  if (name === 'NotAllowedError' || name === 'AbortError') return 'Operação cancelada ou nenhuma passkey encontrada neste aparelho.';
  if (name === 'InvalidStateError') return 'Este aparelho já tem uma passkey desta conta.';
  if (name === 'SecurityError') return 'Passkeys não funcionam neste endereço.';
  if (!isAxiosError(error)) return 'Este aparelho não conseguiu usar a passkey. Confira se ele tem bloqueio de tela ativo.';
  return errorMessage(error);
}
