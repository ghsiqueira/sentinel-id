import { useEffect, useEffectEvent } from 'react';
import axios from 'axios';
import api from '../services/api';
import type { TokenPair } from '../services/session';

export interface StartedLogin {
  request_id: string;
  poll_token: string;
  expires_at: string;
}

type Outcome = 'rejected' | 'expired';

/** Consulta o pedido a cada 2 s até ele ser aprovado, negado ou expirar. */
export function usePasswordlessPoll(
  request: StartedLogin | null,
  onApproved: (tokens: TokenPair) => void,
  onEnded: (outcome: Outcome) => void,
) {
  const approved = useEffectEvent(onApproved);
  const ended = useEffectEvent(onEnded);

  useEffect(() => {
    if (!request) return;
    let active = true;
    let timer: ReturnType<typeof setTimeout>;

    async function poll() {
      try {
        const { data } = await api.post('/auth/passwordless/poll', {
          request_id: request!.request_id,
          poll_token: request!.poll_token,
        });
        if (!active) return;
        if (data.access_token) return approved(data);
        if (data.status === 'REJECTED') return ended('rejected');
      } catch (error) {
        if (!active) return;
        // Queda de rede não cancela o pedido; a próxima consulta tenta de novo.
        if (axios.isAxiosError(error) && error.response?.status === 404) return ended('expired');
      }
      timer = setTimeout(poll, 2000);
    }
    timer = setTimeout(poll, 2000);
    return () => {
      active = false;
      clearTimeout(timer);
    };
  }, [request]);
}
