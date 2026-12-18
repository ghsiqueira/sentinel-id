import { useCallback, useEffect, useState, type FormEvent } from 'react';
import { AppWindow, Plus, RefreshCw, Trash2 } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, Button, Card, Field, Loading } from '../components/ui';

interface Application {
  id: string;
  name: string;
  description: string;
  client_id: string;
  confidential: boolean;
  redirect_uris: string[];
}

const empty = { name: '', description: '', redirect_uris: '', confidential: true };

export default function Applications() {
  const [apps, setApps] = useState<Application[] | null>(null);
  const [form, setForm] = useState(empty);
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

  function handleCreate(e: FormEvent) {
    e.preventDefault();
    run(async () => {
      const redirect_uris = form.redirect_uris.split(/\s+/).filter(Boolean);
      const { data } = await api.post('/applications', { ...form, redirect_uris });
      if (data.client_secret) setSecret({ app: data.name, value: data.client_secret });
      setForm(empty);
    });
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
        {apps?.length === 0 && <p className="p-8 text-center text-slate-500">Nenhuma aplicação. Crie uma para oferecer “Entrar com Sentinel ID”.</p>}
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

      {!canManage && (
        <Alert>Só o dono do Sentinel ID cadastra aplicações. Você continua entrando nos apps normalmente.</Alert>
      )}
      {canManage && (
      <Card title="Nova aplicação" icon={Plus}>
        <p className="px-6 pt-6 text-sm text-slate-400 max-w-xl">
          Dica: projeto novo pode se conectar sozinho. Ele pede em <code className="text-slate-200">POST /api/connect</code>,
          você aprova no link que ele mostrar e ele recebe a chave, sem copiar nada.
        </p>
        <form onSubmit={handleCreate} className="p-6 space-y-4 max-w-xl">
          <Field label="Nome" value={form.name} onChange={(e) => setForm({ ...form, name: e.target.value })} maxLength={100} required />
          <Field label="Descrição (opcional)" value={form.description} onChange={(e) => setForm({ ...form, description: e.target.value })} maxLength={500} />
          <Field label="URIs de retorno (separadas por espaço)" value={form.redirect_uris} onChange={(e) => setForm({ ...form, redirect_uris: e.target.value })} placeholder="https://meuapp.com/callback" required />
          <label className="flex items-center gap-3 text-sm text-slate-300">
            <input type="checkbox" checked={form.confidential} onChange={(e) => setForm({ ...form, confidential: e.target.checked })} className="w-4 h-4" />
            Tem um servidor que consegue guardar o segredo
          </label>
          <Button type="submit"><Plus size={16} /> Criar aplicação</Button>
        </form>
      </Card>
      )}
    </div>
  );
}
