import { useEffect, useState } from 'react';
import { useSearchParams } from 'react-router-dom';
import { Link2, ShieldCheck } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, AuthCard, Button, Loading } from '../components/ui';

interface ConnectInfo {
  name: string;
  description: string;
  redirect_hosts: string[];
  status: 'pending' | 'approved' | 'denied';
}

/** Um projeto pediu para se conectar: o dono confere o endereço e decide. */
export default function Connect() {
  const [params] = useSearchParams();
  const code = params.get('code') ?? '';
  const [info, setInfo] = useState<ConnectInfo | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);
  const [done, setDone] = useState<'approved' | 'denied' | null>(null);

  useEffect(() => {
    api.get<ConnectInfo>(`/connect/${encodeURIComponent(code)}`)
      .then(({ data }) => setInfo(data))
      .catch((err) => setError(errorMessage(err)));
  }, [code]);

  async function decide(approved: boolean) {
    setBusy(true);
    try {
      await api.post(`/connect/${encodeURIComponent(code)}`, { approved });
      setDone(approved ? 'approved' : 'denied');
    } catch (err) {
      setError(errorMessage(err));
    }
    setBusy(false);
  }

  if (error) {
    return <AuthCard icon={Link2} title="Não deu para conectar" subtitle="O pedido pode ter vencido. Peça de novo no projeto."><Alert>{error}</Alert></AuthCard>;
  }
  if (done) {
    return (
      <AuthCard icon={ShieldCheck} title={done === 'approved' ? 'Conectado!' : 'Conexão recusada'}
        subtitle={done === 'approved' ? 'Pode voltar para o projeto: ele já recebeu a chave e aparece em Aplicações.' : 'Nada foi criado.'}>
        <a href="/applications" className="block text-center text-sm text-blue-400 hover:underline">Ver minhas aplicações</a>
      </AuthCard>
    );
  }
  if (!info) return <div className="min-h-screen bg-slate-950"><Loading>Verificando pedido...</Loading></div>;
  if (info.status !== 'pending') {
    return <AuthCard icon={Link2} title="Pedido já respondido" subtitle="Se precisar, peça de novo no projeto."><a href="/applications" className="block text-center text-sm text-blue-400 hover:underline">Ver minhas aplicações</a></AuthCard>;
  }

  return (
    <AuthCard icon={Link2} title={`Conectar ${info.name}?`} subtitle={info.description || 'Este projeto quer usar o login do Sentinel ID.'}>
      <p className="text-sm text-slate-400 mb-2">Ele vai receber o login neste endereço:</p>
      <ul className="mb-4 space-y-1">
        {info.redirect_hosts.map((host) => (
          <li key={host} className="text-lg font-semibold text-white break-all">{host}</li>
        ))}
      </ul>
      <p className="text-xs text-slate-500 mb-6">Só aprove se você acabou de pedir isso e reconhece o endereço.</p>
      <div className="grid grid-cols-2 gap-3">
        <Button variant="neutral" disabled={busy} onClick={() => decide(false)}>Recusar</Button>
        <Button disabled={busy} onClick={() => decide(true)}>Conectar</Button>
      </div>
    </AuthCard>
  );
}
