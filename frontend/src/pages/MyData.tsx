import { useState } from 'react';
import { useNavigate } from 'react-router-dom';
import { Download, Power } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { session } from '../services/session';
import { Alert, Button, Card } from '../components/ui';

export default function MyData() {
  const navigate = useNavigate();
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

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
    if (!window.confirm('Sair de todos os lugares? Desconecta todos os aparelhos, inclusive este, e dos apps conectados.')) return;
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
              Perdeu um aparelho ou viu um acesso estranho? Saia de todos os lugares de uma vez. Os apps conectados
              também.
            </p>
            <Button variant="danger" onClick={leaveAll}><Power className="w-4 h-4" /> Sair de todos</Button>
          </div>
        </div>
      </Card>
    </div>
  );
}
