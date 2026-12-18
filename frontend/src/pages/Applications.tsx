import { useCallback, useEffect, useState } from 'react';
import { AppWindow, Plug, RefreshCw, Trash2 } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, Button, Card, Loading } from '../components/ui';

interface Application {
  id: string;
  name: string;
  description: string;
  client_id: string;
  confidential: boolean;
  redirect_uris: string[];
}

export default function Applications() {
  const [apps, setApps] = useState<Application[] | null>(null);
  const [secret, setSecret] = useState<{ app: string; value: string } | null>(null);
  const [error, setError] = useState('');
  const [canManage, setCanManage] = useState(true);

  const load = useCallback(() => {
    api.get<Application[]>('/applications').then(({ data }) => setApps(data)).catch((err) => setError(errorMessage(err)));
  }, []);
  useEffect(load, [load]);
  useEffect(() => {
    api.get<{ can_manage: boolean }>('/applications/access').then(({ data }) => setCanManage(data.can_manage)).catch(() => {});
  }, []);

  async function run(action: () => Promise<void>) {
    setError('');
    setSecret(null);
    try {
      await action();
      load();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  function handleRotate(app: Application) {
    if (!window.confirm(`Gerar um novo segredo para "${app.name}"? O atual para de funcionar na hora.`)) return;
    run(async () => {
      const { data } = await api.post(`/applications/${app.id}/rotate-secret`);
      setSecret({ app: app.name, value: data.client_secret });
    });
  }

  function handleDelete(app: Application) {
    if (!window.confirm(`Excluir "${app.name}"? Ninguém mais conseguirá entrar nela com o Sentinel ID.`)) return;
    run(async () => { await api.delete(`/applications/${app.id}`); });
  }

  return (
    <div className="space-y-8">
      {error && <Alert>{error}</Alert>}
      {secret && (
        <Alert kind="success">
          Segredo de {secret.app} (copie agora, não será mostrado de novo):
          <code className="block mt-2 break-all text-white">{secret.value}</code>
        </Alert>
      )}

      <Card title="Minhas aplicações" icon={AppWindow}>
        {!apps && !error && <Loading>Carregando...</Loading>}
        {apps?.length === 0 && <p className="p-8 text-center text-slate-500">Nenhuma aplicação conectada ainda.</p>}
        <ul className="divide-y divide-slate-800">
          {apps?.map((app) => (
            <li key={app.id} className="p-6 flex flex-col sm:flex-row justify-between gap-4">
              <div className="min-w-0">
                <h3 className="font-semibold text-white">{app.name}</h3>
                {app.description && <p className="text-sm text-slate-400">{app.description}</p>}
                <p className="text-xs text-slate-400 mt-2">Client ID: <code className="text-slate-200 break-all">{app.client_id}</code></p>
                <p className="text-xs text-slate-400 mt-1">{app.confidential ? 'Com servidor (usa segredo)' : 'Pública (somente PKCE)'} · Retorno: {app.redirect_uris.join(', ')}</p>
              </div>
              <div className="flex gap-2 self-start">
                {app.confidential && <Button variant="neutral" onClick={() => handleRotate(app)}><RefreshCw size={16} /> Novo segredo</Button>}
                <Button variant="danger" onClick={() => handleDelete(app)} aria-label={`Excluir ${app.name}`}><Trash2 size={16} /></Button>
              </div>
            </li>
          ))}
        </ul>
      </Card>

      {canManage ? (
        <Card title="Conectar um projeto novo" icon={Plug}>
          <p className="p-6 text-sm text-slate-400 max-w-xl">
            Não precisa cadastrar nada aqui. O projeto novo pede para se conectar e mostra um link;
            você abre, confere o nome e o endereço dele e toca em Conectar. Ele recebe a chave sozinho.
          </p>
        </Card>
      ) : (
        <Alert>Só o dono do Sentinel ID conecta aplicações. Você continua entrando nos apps normalmente.</Alert>
      )}
    </div>
  );
}
