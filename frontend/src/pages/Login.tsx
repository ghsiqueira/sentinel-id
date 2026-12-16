import { useState, type FormEvent } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { ArrowRight, Fingerprint, KeyRound, Loader2, Lock, Mail, QrCode, Smartphone } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { loginWithPasskey, passkeyError, passkeysSupported } from '../services/passkey';
import { safeNext, session, type TokenPair } from '../services/session';
import { usePasswordlessPoll, type StartedLogin } from '../hooks/usePasswordlessPoll';
import { Alert, AuthCard, Button, Field } from '../components/ui';

export default function Login() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [email, setEmail] = useState('');
  const [password, setPassword] = useState('');
  const [code, setCode] = useState('');
  const [mfaToken, setMfaToken] = useState<string | null>(null);
  const [prompt, setPrompt] = useState<StartedLogin | null>(null);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  function finish(tokens: TokenPair) {
    session.save(tokens);
    navigate(safeNext(params.get('next')), { replace: true });
  }

  usePasswordlessPoll(prompt, finish, (outcome) => {
    setPrompt(null);
    setError(outcome === 'rejected'
      ? 'Login negado no celular.'
      : 'O pedido expirou. Confira se o celular de confiança está cadastrado e com o app aberto.');
  });

  async function attempt(action: () => Promise<void>, describe = errorMessage) {
    setError('');
    setLoading(true);
    try {
      await action();
    } catch (err) {
      setError(describe(err));
    } finally {
      setLoading(false);
    }
  }

  function handleLogin(e: FormEvent) {
    e.preventDefault();
    attempt(async () => {
      const { data } = await api.post('/auth/login', { email, password });
      if (data.mfa_required) {
        setPassword('');
        setMfaToken(data.mfa_token);
      } else {
        finish(data);
      }
    });
  }

  function handleMFA(e: FormEvent) {
    e.preventDefault();
    attempt(async () => {
      const { data } = await api.post('/auth/mfa/verify', { mfa_token: mfaToken, code });
      finish(data);
    });
  }

  if (prompt) {
    return (
      <AuthCard icon={Smartphone} title="Verifique seu celular" subtitle="Se esta conta tiver um celular de confiança, o pedido aparecerá no app Sentinel Guard.">
        <div className="flex justify-center items-center text-emerald-500 gap-2 mb-8" role="status">
          <Loader2 className="w-5 h-5 animate-spin" />
          <span className="text-sm font-medium">Aguardando aprovação...</span>
        </div>
        <Button variant="neutral" className="w-full" onClick={() => setPrompt(null)}>Cancelar e usar senha</Button>
      </AuthCard>
    );
  }

  if (mfaToken) {
    return (
      <AuthCard icon={KeyRound} title="Verificação em duas etapas" subtitle="Digite o código do app autenticador ou um código de recuperação.">
        <form onSubmit={handleMFA} className="space-y-4">
          {error && <Alert>{error}</Alert>}
          <Field label="Código" icon={KeyRound} value={code} onChange={(e) => setCode(e.target.value)} autoComplete="one-time-code" autoFocus required />
          <Button type="submit" disabled={loading} className="w-full">Confirmar</Button>
          <Button variant="neutral" className="w-full" onClick={() => { setMfaToken(null); setCode(''); setError(''); }}>Voltar</Button>
        </form>
      </AuthCard>
    );
  }

  return (
    <AuthCard title="Bem-vindo de volta" subtitle="Acesse sua conta Sentinel ID">
      <form onSubmit={handleLogin} className="space-y-4">
        {error && <Alert>{error}</Alert>}
        <Field label="E-mail" icon={Mail} type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="seu@email.com" autoComplete="username" required />
        <Field label="Senha" icon={Lock} type="password" value={password} onChange={(e) => setPassword(e.target.value)} placeholder="••••••••" autoComplete="current-password" required />
        <p className="text-right">
          <Link to="/forgot-password" className="text-sm text-blue-500 hover:text-blue-400 transition-colors">Esqueci minha senha</Link>
        </p>
        <Button type="submit" disabled={loading} className="w-full mt-2 py-3">
          {loading ? <Loader2 className="w-5 h-5 animate-spin" /> : <>Entrar <ArrowRight className="w-5 h-5" /></>}
        </Button>

        <div className="flex items-center gap-3 py-2 text-sm text-slate-500">
          <div className="flex-1 border-t border-slate-800" /> Acesso sem senha <div className="flex-1 border-t border-slate-800" />
        </div>

        {passkeysSupported && (
          <Button
            variant="neutral"
            className="w-full"
            disabled={loading}
            onClick={() => attempt(async () => finish(await loginWithPasskey()), passkeyError)}
          >
            <Fingerprint size={18} /> Entrar com passkey
          </Button>
        )}
        <div className="grid grid-cols-2 gap-3">
          <Button
            variant="success"
            disabled={loading || !email}
            onClick={() => attempt(async () => setPrompt((await api.post('/auth/prompt/init', { email })).data))}
          >
            <Smartphone size={18} /> Usar celular
          </Button>
          <Button variant="neutral" onClick={() => navigate(`/qr-login?${params}`)}><QrCode size={18} /> QR Code</Button>
        </div>
      </form>
      <p className="mt-6 text-center">
        <Link to={`/register?${params}`} className="text-slate-400 hover:text-white text-sm transition-colors">
          Não tem uma conta? <span className="text-blue-500">Cadastre-se</span>
        </Link>
      </p>
    </AuthCard>
  );
}
