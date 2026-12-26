import { useCallback, useEffect, useState } from 'react';
import { Clock, ExternalLink, Link2, Unplug } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { describeDevice } from '../services/device';
import { Alert, Button, Card, Loading } from '../components/ui';

interface AppUse {
  app_id: string;
  app: string;
  url: string;
  last_at: string;
  location: string;
  user_agent: string;
  connected: boolean;
}

const date = (value: string) => new Date(value).toLocaleString('pt-BR', { dateStyle: 'short', timeStyle: 'short' });

export default function ConnectedApps() {
  const [apps, setApps] = useState<AppUse[] | null>(null);
  const [error, setError] = useState('');
  const [done, setDone] = useState('');
  const [leaving, setLeaving] = useState('');

  const load = useCallback(() => {
    api.get<AppUse[]>('/users/apps')
      .then(({ data }) => setApps(data.filter((use) => use.connected)))
      .catch((err) => setError(errorMessage(err)));
  }, []);
  useEffect(load, [load]);

  async function disconnect(use: AppUse) {
    if (!window.confirm(`Desconectar do ${use.app}? Você sai dele em todos os aparelhos. Para voltar, é só entrar de novo.`)) return;
    setError('');
    setDone('');
    setLeaving(use.app_id);
    try {
      await api.delete(`/users/apps/${use.app_id}`);
      setApps((current) => current && current.filter((item) => item.app_id !== use.app_id));
      setDone(`Você saiu do ${use.app}.`);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLeaving('');
    }
  }

  return (
    <div className="space-y-8">
      {error && <Alert>{error}</Alert>}
      {done && <Alert kind="success">{done}</Alert>}
      <Card title="Apps conectados" icon={Link2}>
        {!apps ? (
          !error && <div className="p-6"><Loading>Carregando...</Loading></div>
        ) : apps.length === 0 ? (
          <p className="p-6 text-sm text-slate-400">Nenhum app conectado. Os sites e apps em que você entrar com o Sentinel ID aparecem aqui.</p>
        ) : (
          <ul className="divide-y divide-slate-800">
            {apps.map((use) => (
              <li key={use.app_id} className="p-6 flex flex-col sm:flex-row justify-between sm:items-center gap-4">
                <div className="min-w-0 space-y-1">
                  <h3 className="text-lg text-white font-semibold">{use.app}</h3>
                  <a href={use.url} target="_blank" rel="noreferrer" className="inline-flex max-w-full items-center gap-1.5 text-sm text-blue-400 hover:underline">
                    <span className="break-all">{use.url.replace(/^https?:\/\//, '')}</span> <ExternalLink className="w-3.5 h-3.5 shrink-0" aria-hidden />
                  </a>
                  <p className="text-sm text-slate-400 flex items-start gap-1.5">
                    <Clock className="w-4 h-4 mt-0.5 shrink-0 text-slate-500" aria-hidden />
                    <span>Último login em {date(use.last_at)} · {describeDevice(use.user_agent).name}{use.location && ` · ${use.location}`}</span>
                  </p>
                  {leaving === use.app_id && <p role="status" className="text-sm text-slate-400">Avisando o app. Se ele estiver dormindo, leva até um minuto.</p>}
                </div>
                <Button variant="danger" className="shrink-0" disabled={!!leaving} aria-label={`Desconectar do ${use.app}`} onClick={() => disconnect(use)}>
                  <Unplug className="w-4 h-4" /> {leaving === use.app_id ? 'Desconectando...' : 'Desconectar'}
                </Button>
              </li>
            ))}
          </ul>
        )}
      </Card>
    </div>
  );
}
