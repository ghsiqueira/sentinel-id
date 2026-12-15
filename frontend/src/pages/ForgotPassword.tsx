import { useState, type FormEvent } from 'react';
import { Link } from 'react-router-dom';
import { KeyRound, Mail } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, AuthCard, Button, Field } from '../components/ui';

export default function ForgotPassword() {
  const [email, setEmail] = useState('');
  const [sent, setSent] = useState(false);
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleSubmit(e: FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.post('/auth/password/forgot', { email });
      setSent(true);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthCard icon={KeyRound} title="Recuperar senha" subtitle="Enviaremos um link para você criar uma senha nova.">
      {sent ? (
        <div className="space-y-4">
          <Alert kind="success">Se houver uma conta com {email}, o link chegará em instantes.</Alert>
          <p className="text-sm text-slate-400 text-center">Ele vale por 30 minutos. Se não aparecer, confira o spam.</p>
        </div>
      ) : (
        <form onSubmit={handleSubmit} className="space-y-4">
          {error && <Alert>{error}</Alert>}
          <Field label="E-mail" icon={Mail} type="email" value={email} onChange={(e) => setEmail(e.target.value)} placeholder="seu@email.com" autoComplete="username" required />
          <Button type="submit" disabled={loading} className="w-full py-3">{loading ? 'Enviando...' : 'Enviar link'}</Button>
        </form>
      )}
      <p className="mt-6 text-center">
        <Link to="/login" className="text-sm text-blue-500 hover:text-blue-400 transition-colors">Voltar ao login</Link>
      </p>
    </AuthCard>
  );
}
