import { useEffect, useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { KeyRound, Lock } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { session } from '../services/session';
import { isStrongPassword } from '../services/password';
import { Alert, AuthCard, Button, Field } from '../components/ui';
import PasswordStrength from '../components/PasswordStrength';

const linkStyle = 'text-sm text-blue-500 hover:text-blue-400 transition-colors';

export default function ResetPassword() {
  const [token] = useState(() => new URLSearchParams(window.location.hash.slice(1)).get('token'));
  const [password, setPassword] = useState('');
  const [confirmation, setConfirmation] = useState('');
  const [done, setDone] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  // Tira o token da barra de endereços e do histórico.
  useEffect(() => window.history.replaceState(window.history.state, '', window.location.pathname), []);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    if (password !== confirmation) {
      setError('As senhas não são iguais.');
      return;
    }
    setError('');
    setLoading(true);
    try {
      await api.post('/auth/password/reset', { token, password });
      session.clear();
      setDone(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  if (done) {
    return (
      <AuthCard icon={KeyRound} title="Senha alterada" subtitle="Todos os dispositivos foram desconectados.">
        <Alert kind="success">Pronto! Entre com a senha nova.</Alert>
        <p className="mt-6 text-center"><Link to="/login" className={linkStyle}>Ir para o login</Link></p>
      </AuthCard>
    );
  }

  return (
    <AuthCard icon={KeyRound} title="Criar nova senha" subtitle="Ao trocar a senha, todos os dispositivos serão desconectados.">
      {token ? (
        <form onSubmit={handleSubmit} className="space-y-4">
          {error && <Alert>{error}</Alert>}
          <Field label="Nova senha" icon={Lock} type="password" value={password} onChange={(e) => setPassword(e.target.value)} autoComplete="new-password" required />
          <PasswordStrength password={password} />
          <Field label="Repita a senha" icon={Lock} type="password" value={confirmation} onChange={(e) => setConfirmation(e.target.value)} autoComplete="new-password" required />
          <Button type="submit" disabled={loading || !isStrongPassword(password)} className="w-full py-3">{loading ? 'Salvando...' : 'Salvar senha'}</Button>
        </form>
      ) : (
        <Alert>Link incompleto. Abra o link do e-mail de novo ou peça outro.</Alert>
      )}
      <p className="mt-6 text-center"><Link to="/forgot-password" className={linkStyle}>Pedir um novo link</Link></p>
    </AuthCard>
  );
}
