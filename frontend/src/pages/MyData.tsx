import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { AppWindow, Download, MapPin, Power } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { describeDevice } from '../services/device';
import { session } from '../services/session';
import { Alert, Button, Card, Loading } from '../components/ui';

interface AppUse {
  app: string;
  logins: number;
  first_at: string;
  last_at: string;
  location: string;
  user_agent: string;
}

const date = (value: string) => new Date(value).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

export default function MyData() {
  const navigate = useNavigate();
  const [apps, setApps] = useState<AppUse[] | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  useEffect(() => {
    api.get<AppUse[]>('/users/apps').then(({ data }) => setApps(data)).catch((err) => setError(errorMessage(err)));
  }, []);

  async function download() {
    setBusy(true);
    setError('');
    try {
      const { data } = await api.get('/users/export');
      const url = URL.createObjectURL(new Blob([JSON.stringify(data, null, 2)], { type: 'application/json' }));
      const link = Object.assign(document.createElement('a'), { href: url, download: 'sentinel-meus-dados.json' });
      link.click();
      URL.revokeObjectURL(url);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setBusy(false);
    }
  }

  async function leaveAll() {
    if (!window.confirm('Sair de todos os lugares? Desconecta todos os aparelhos, inclusive este, e corta o acesso dos apps.')) return;
    try {
      await api.post('/users/revoke-all');
      session.clear();
      navigate('/login');
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  return (
    <div className="space-y-8">
      {error && <Alert>{error}</Alert>}
      <Card title="Apps em que você entrou" icon={AppWindow}>
        {!apps ? (
          !error && <div className="p-6"><Loading>Carregando...</Loading></div>
        ) : apps.length === 0 ? (
          <p className="p-6 text-sm text-slate-400">Você ainda não entrou em nenhum app com o Sentinel ID.</p>
        ) : (
          <ul className="divide-y divide-slate-800">
            {apps.map((use) => (
              <li key={use.app} className="px-6 py-4">
                <p className="text-white font-semibold">{use.app}</p>
                <p className="text-sm text-slate-400">
                  Último acesso em {date(use.last_at)} · {describeDevice(use.user_agent).name}
                </p>
                <p className="text-sm text-slate-400 flex items-center gap-1">
                  <MapPin className="w-3.5 h-3.5" aria-hidden /> {use.location || 'Local não registrado'}
                </p>
                <p className="text-xs text-slate-500">
                  {use.logins === 1 ? '1 entrada' : `${use.logins} entradas`} desde {date(use.first_at)}
                </p>
              </li>
            ))}
          </ul>
        )}
      </Card>
      <Card title="Seus dados" icon={Download}>
        <div className="p-6 space-y-6">
          <div className="flex flex-col sm:flex-row justify-between sm:items-center gap-4">
            <p className="text-sm text-slate-400">
              Baixe tudo o que o Sentinel guarda sobre você: perfil, aparelhos, passkeys, apps e o histórico inteiro.
              Senhas e segredos ficam de fora.
            </p>
            <Button variant="neutral" onClick={download} disabled={busy}>
              <Download className="w-4 h-4" /> {busy ? 'Preparando...' : 'Baixar meus dados'}
            </Button>
          </div>
          <div className="flex flex-col sm:flex-row justify-between sm:items-center gap-4 border-t border-slate-800 pt-6">
            <p className="text-sm text-slate-400">
              Perdeu um aparelho ou viu um acesso estranho? Saia de todos os lugares de uma vez. Os apps perdem o acesso
              também.
            </p>
            <Button variant="danger" onClick={leaveAll}><Power className="w-4 h-4" /> Sair de todos</Button>
          </div>
        </div>
      </Card>
    </div>
  );
}
