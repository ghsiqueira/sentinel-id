import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Check, ShieldCheck } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, AuthCard, Button, Loading } from '../components/ui';

interface Consent {
  name: string;
  description: string;
  scopes: string[];
  redirect_host: string;
}

const scopeLabels: Record<string, string> = {
  openid: 'Confirmar sua identidade',
  profile: 'Ver seu nome',
  email: 'Ver seu e-mail',
};

/** Tela de consentimento do OpenID Connect. */
export default function Authorize() {
  const [params] = useSearchParams();
  const [consent, setConsent] = useState<Consent | null>(null);
  const [account, setAccount] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    Promise.all([api.get<Consent>('/oauth/authorize', { params }), api.get('/users/me')])
      .then(([info, me]) => { setConsent(info.data); setAccount(me.data.email); })
      .catch((err) => setError(errorMessage(err)));
  }, [params]);

  async function decide(approved: boolean) {
    setBusy(true);
    try {
      const { data } = await api.post('/oauth/authorize', { ...Object.fromEntries(params), approved });
      window.location.assign(data.redirect_to);
    } catch (err) {
      setError(errorMessage(err));
      setBusy(false);
    }
  }

  if (error) {
    return <AuthCard icon={ShieldCheck} title="Pedido inválido" subtitle="A aplicação enviou um pedido que não pode ser atendido."><Alert>{error}</Alert></AuthCard>;
  }
  if (!consent) return <div className="min-h-screen bg-slate-950"><Loading>Verificando aplicação...</Loading></div>;

  return (
    <AuthCard icon={ShieldCheck} title={`Entrar em ${consent.name}`} subtitle={consent.description || 'Esta aplicação quer usar sua conta Sentinel ID.'}>
      <p className="text-sm text-slate-400 mb-3">Como <strong className="text-white">{account}</strong>, você permite:</p>
      <ul className="space-y-2 mb-6">
        {consent.scopes.map((scope) => (
          <li key={scope} className="flex items-center gap-2 text-slate-200"><Check className="w-4 h-4 text-emerald-400" /> {scopeLabels[scope] ?? scope}</li>
        ))}
      </ul>
      <div className="grid grid-cols-2 gap-3">
        <Button variant="neutral" disabled={busy} onClick={() => decide(false)}>Cancelar</Button>
        <Button disabled={busy} onClick={() => decide(true)}>Permitir</Button>
      </div>
      <p className="mt-6 text-xs text-center text-slate-500">Você voltará para {consent.redirect_host}</p>
    </AuthCard>
  );
}
