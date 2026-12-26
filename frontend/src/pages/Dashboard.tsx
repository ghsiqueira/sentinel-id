import { useCallback, useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Activity, AlertTriangle, Clock, Laptop, MapPin, RefreshCw, Smartphone, Trash2 } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { session } from '../services/session';
import { describeDevice } from '../services/device';
import { Alert, Button, Card, Loading } from '../components/ui';

interface Profile {
  full_name: string;
  email: string;
}

interface Session {
  id: string;
  device_info: string;
  ip_address: string;
  location: string;
  is_current: boolean;
  created_at: string;
  last_used_at: string;
}

export default function Dashboard() {
  const navigate = useNavigate();
  const [user, setUser] = useState<Profile | null>(null);
  const [sessions, setSessions] = useState<Session[]>([]);
  const [error, setError] = useState('');

  const load = useCallback(() => {
    Promise.all([api.get<Profile>('/users/me'), api.get<Session[]>('/users/sessions')])
      .then(([me, list]) => { setUser(me.data); setSessions(list.data); setError(''); })
      .catch((err) => setError(errorMessage(err)));
  }, []);

  useEffect(() => {
    load();
    window.addEventListener('focus', load);
    return () => window.removeEventListener('focus', load);
  }, [load]);

  async function handleRevokeSession(id: string) {
    if (!window.confirm('Tem certeza que deseja desconectar este dispositivo?')) return;
    try {
      await api.delete(`/users/sessions/${id}`);
      setSessions((current) => current.filter((s) => s.id !== id));
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  async function handleRevokeAll() {
    if (!window.confirm('ALERTA: isso desconectará todos os seus dispositivos, inclusive este, e os apps conectados. Continuar?')) return;
    try {
      await api.post('/users/revoke-all');
      session.clear();
      navigate('/login');
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  if (!user) {
    return error
      ? <div className="space-y-4 text-center"><Alert>{error}</Alert><Button onClick={load}>Tentar de novo</Button></div>
      : <Loading>Acessando Comando Central...</Loading>;
  }

  return (
    <div className="space-y-8">
      <div>
        <h1 className="text-2xl font-bold text-white">Olá, {user.full_name.split(' ')[0]}</h1>
        <p className="text-slate-400 text-sm">{user.email}</p>
      </div>
      {error && <Alert>{error}</Alert>}

      <div className="grid grid-cols-1 md:grid-cols-3 gap-6">
        <div className="bg-slate-900 border border-slate-800 p-6 rounded-2xl flex flex-col justify-center items-center text-center shadow-lg">
          <Activity className="w-8 h-8 text-emerald-500 mb-3" />
          <span className="text-3xl font-bold text-white">{sessions.length}</span>
          <span className="text-slate-400 text-sm mt-1">{sessions.length === 1 ? 'Dispositivo ativo' : 'Dispositivos ativos'}</span>
        </div>
        <div className="md:col-span-2 bg-slate-900 border border-slate-800 p-6 rounded-2xl flex flex-col sm:flex-row items-center justify-between shadow-lg gap-4">
          <div>
            <h2 className="text-lg font-bold text-white flex items-center gap-2">
              <AlertTriangle className="w-5 h-5 text-red-500" /> Zona de perigo
            </h2>
            <p className="text-slate-400 text-sm mt-1 max-w-sm">
              Suspeita de invasão? Desconecte todos os dispositivos e apps de uma vez.
            </p>
          </div>
          <Button variant="danger" className="w-full sm:w-auto" onClick={handleRevokeAll}>DERRUBAR TUDO</Button>
        </div>
      </div>

      <Card
        title="Dispositivos conectados"
        icon={Laptop}
        action={<button type="button" onClick={load} title="Atualizar" aria-label="Atualizar" className="p-2 text-slate-400 hover:text-white"><RefreshCw className="w-5 h-5" /></button>}
      >
        <ul className="divide-y divide-slate-800">
          {sessions.map((item) => {
            const device = describeDevice(item.device_info);
            return (
              <li key={item.id} className="p-6 flex flex-col sm:flex-row justify-between items-start sm:items-center gap-4 hover:bg-slate-800/30 transition-colors">
                <div className="flex items-start gap-4">
                  <div className="p-3 bg-slate-800 rounded-xl border border-slate-700 mt-1">
                    {device.mobile ? <Smartphone className="w-6 h-6 text-emerald-400" /> : <Laptop className="w-6 h-6 text-blue-400" />}
                  </div>
                  <div>
                    <div className="flex flex-wrap items-center gap-3 mb-1">
                      <h3 className="font-semibold text-white text-lg" title={item.device_info}>{device.name}</h3>
                      {item.is_current && (
                        <span className="px-2.5 py-0.5 text-xs font-bold bg-green-500/10 text-green-400 border border-green-500/20 rounded-full">Sessão atual</span>
                      )}
                    </div>
                    <div className="flex flex-col sm:flex-row sm:items-center gap-2 sm:gap-6 text-sm text-slate-400">
                      <span className="flex items-center gap-1.5"><MapPin className="w-4 h-4 text-slate-500" /> {item.location} ({item.ip_address})</span>
                      <span className="flex items-center gap-1.5"><Clock className="w-4 h-4 text-slate-500" /> Último uso: {new Date(item.last_used_at).toLocaleString('pt-BR')}</span>
                    </div>
                  </div>
                </div>
                {!item.is_current && (
                  <button
                    type="button"
                    onClick={() => handleRevokeSession(item.id)}
                    className="p-2 text-slate-500 hover:text-red-400 hover:bg-red-400/10 rounded-lg transition-colors ml-auto sm:ml-0"
                    title="Desconectar dispositivo"
                    aria-label={`Desconectar ${device.name}`}
                  >
                    <Trash2 className="w-5 h-5" />
                  </button>
                )}
              </li>
            );
          })}
        </ul>
      </Card>
    </div>
  );
}
