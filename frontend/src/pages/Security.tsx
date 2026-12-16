import { useCallback, useEffect, useState, type FormEvent } from 'react';
import QRCode from 'react-qr-code';
import { Fingerprint, KeyRound, Lock, Smartphone, Tag } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { describeDevice } from '../services/device';
import { addPasskey, passkeyError, passkeysSupported } from '../services/passkey';
import { Alert, Button, Card, Field, Loading } from '../components/ui';

interface Profile {
  mfa_enabled: boolean;
  trusted_device: { name: string; created_at: string } | null;
}

export default function Security() {
  const [profile, setProfile] = useState<Profile | null>(null);
  const [error, setError] = useState('');

  const load = useCallback(() => {
    api.get<Profile>('/users/me').then(({ data }) => setProfile(data)).catch((err) => setError(errorMessage(err)));
  }, []);
  useEffect(load, [load]);

  async function removeDevice() {
    if (!window.confirm('Remover o celular de confiança? O login por QR e por celular deixará de funcionar.')) return;
    try {
      await api.delete('/users/trusted-device');
      load();
    } catch (err) {
      setError(errorMessage(err));
    }
  }

  if (!profile) return error ? <Alert>{error}</Alert> : <Loading>Carregando...</Loading>;

  return (
    <div className="space-y-8">
      {error && <Alert>{error}</Alert>}
      <Card title="Passkeys" icon={Fingerprint}>
        <Passkeys />
      </Card>
      <Card title="Verificação em duas etapas" icon={KeyRound}>
        <div className="p-6"><TwoFactor enabled={profile.mfa_enabled} onChange={load} /></div>
      </Card>
      <Card title="Celular de confiança" icon={Smartphone}>
        <div className="p-6 flex flex-col sm:flex-row justify-between sm:items-center gap-4">
          {profile.trusted_device ? (
            <>
              <div>
                <p className="text-white font-semibold">{profile.trusted_device.name}</p>
                <p className="text-sm text-slate-400">Cadastrado em {new Date(profile.trusted_device.created_at).toLocaleString('pt-BR')}</p>
              </div>
              <Button variant="danger" onClick={removeDevice}>Remover</Button>
            </>
          ) : (
            <p className="text-sm text-slate-400">Nenhum celular cadastrado. Entre no app Sentinel Guard para cadastrar o seu e aprovar logins sem senha.</p>
          )}
        </div>
      </Card>
    </div>
  );
}

interface Passkey {
  id: string;
  name: string;
  created_at: string;
  last_used_at: string | null;
}

const date = (value: string) => new Date(value).toLocaleString('pt-BR');

function Passkeys() {
  const [passkeys, setPasskeys] = useState<Passkey[]>([]);
  const [name, setName] = useState(() => describeDevice(navigator.userAgent).name);
  const [password, setPassword] = useState('');
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  const load = useCallback(() => {
    api.get<Passkey[]>('/users/passkeys').then(({ data }) => setPasskeys(data)).catch((err) => setError(errorMessage(err)));
  }, []);
  useEffect(load, [load]);

  async function attempt(action: () => Promise<unknown>) {
    setError('');
    setBusy(true);
    try {
      await action();
      load();
    } catch (err) {
      setError(passkeyError(err));
    } finally {
      setBusy(false);
    }
  }

  function add(e: FormEvent) {
    e.preventDefault();
    attempt(async () => {
      await addPasskey(name, password);
      setPassword('');
    });
  }

  function remove(passkey: Passkey) {
    if (!window.confirm(`Remover a passkey "${passkey.name}"? Ela não servirá mais para entrar.`)) return;
    attempt(() => api.delete(`/users/passkeys/${passkey.id}`));
  }

  return (
    <>
      {passkeys.length > 0 && (
        <ul className="divide-y divide-slate-800 border-b border-slate-800">
          {passkeys.map((passkey) => (
            <li key={passkey.id} className="px-6 py-4 flex flex-col sm:flex-row justify-between sm:items-center gap-4">
              <div>
                <p className="text-white font-semibold">{passkey.name}</p>
                <p className="text-sm text-slate-400">
                  Criada em {date(passkey.created_at)} · {passkey.last_used_at ? `Último uso em ${date(passkey.last_used_at)}` : 'Nunca usada'}
                </p>
              </div>
              <Button variant="danger" disabled={busy} onClick={() => remove(passkey)}>Remover</Button>
            </li>
          ))}
        </ul>
      )}
      <div className="p-6 space-y-4">
        <p className="text-sm text-slate-400">Entre com a digital, o rosto ou o PIN do aparelho, sem senha nem código.</p>
        {error && <Alert>{error}</Alert>}
        {passkeysSupported ? (
          <form onSubmit={add} className="space-y-4 max-w-md">
            <Field label="Nome" icon={Tag} value={name} onChange={(e) => setName(e.target.value)} maxLength={100} required />
            <Field label="Senha atual" icon={Lock} type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required />
            <Button type="submit" disabled={busy}>Adicionar passkey</Button>
          </form>
        ) : (
          <p className="text-sm text-slate-400">Este navegador não aceita passkeys.</p>
        )}
      </div>
    </>
  );
}

function TwoFactor({ enabled, onChange }: { enabled: boolean; onChange: () => void }) {
  const [password, setPassword] = useState('');
  const [code, setCode] = useState('');
  const [setup, setSetup] = useState<{ secret: string; otpauth_url: string } | null>(null);
  const [recovery, setRecovery] = useState<string[] | null>(null);
  const [error, setError] = useState('');
  const [busy, setBusy] = useState(false);

  function submit(action: () => Promise<void>) {
    return async (e: FormEvent) => {
      e.preventDefault();
      setError('');
      setBusy(true);
      try {
        await action();
        setPassword('');
        setCode('');
      } catch (err) {
        setError(errorMessage(err));
      } finally {
        setBusy(false);
      }
    };
  }

  if (recovery) {
    return (
      <div className="space-y-4">
        <Alert kind="success">Verificação ativada. Guarde estes códigos: eles não serão mostrados de novo.</Alert>
        <p className="text-sm text-slate-400">Cada código substitui o autenticador uma única vez, caso você perca o celular.</p>
        <ul className="grid sm:grid-cols-2 gap-2 font-mono text-white bg-slate-950 border border-slate-800 rounded-lg p-4">
          {recovery.map((item) => <li key={item}>{item}</li>)}
        </ul>
        <Button onClick={() => { setRecovery(null); onChange(); }}>Já guardei</Button>
      </div>
    );
  }

  if (setup) {
    const enable = submit(async () => {
      const { data } = await api.post('/users/mfa/enable', { code });
      setSetup(null);
      setRecovery(data.recovery_codes);
    });
    return (
      <form onSubmit={enable} className="flex flex-col sm:flex-row gap-6">
        <div className="bg-white p-4 rounded-xl self-start"><QRCode value={setup.otpauth_url} size={168} /></div>
        <div className="space-y-4 flex-1">
          <p className="text-sm text-slate-400">Escaneie com o app autenticador ou digite a chave:</p>
          <code className="block break-all text-xs text-slate-200 bg-slate-950 border border-slate-800 rounded-lg p-3">{setup.secret}</code>
          {error && <Alert>{error}</Alert>}
          <Field label="Código de 6 dígitos" icon={KeyRound} value={code} onChange={(e) => setCode(e.target.value)} inputMode="numeric" autoComplete="one-time-code" required />
          <div className="flex gap-3">
            <Button type="submit" disabled={busy}>Ativar</Button>
            <Button variant="neutral" onClick={() => { setSetup(null); setError(''); }}>Cancelar</Button>
          </div>
        </div>
      </form>
    );
  }

  const action = enabled
    ? submit(async () => { await api.post('/users/mfa/disable', { password, code }); onChange(); })
    : submit(async () => { setSetup((await api.post('/users/mfa/setup', { password })).data); });

  return (
    <form onSubmit={action} className="space-y-4 max-w-md">
      <p className="text-sm text-slate-400">
        {enabled
          ? 'Ativa. O login com senha também pede um código do autenticador.'
          : 'Inativa. Ative para exigir um código do autenticador, além da senha.'}
      </p>
      {error && <Alert>{error}</Alert>}
      <Field label="Senha atual" icon={Lock} type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="current-password" required />
      {enabled && <Field label="Código" icon={KeyRound} value={code} onChange={(e) => setCode(e.target.value)} autoComplete="one-time-code" required />}
      <Button type="submit" variant={enabled ? 'danger' : 'primary'} disabled={busy}>{enabled ? 'Desativar' : 'Configurar'}</Button>
    </form>
  );
}
