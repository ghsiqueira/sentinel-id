import { useState, type FormEvent } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import { CheckCircle, FileText, Lock, Mail, User, UserPlus } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, AuthCard, Button, Field } from '../components/ui';
import PasswordStrength from '../components/PasswordStrength';
import { isStrongPassword } from '../services/password';

function formatCPF(value: string) {
  return value.replace(/\D/g, '').slice(0, 11)
    .replace(/(\d{3})(\d)/, '$1.$2').replace(/(\d{3})(\d)/, '$1.$2').replace(/(\d{3})(\d{1,2})$/, '$1-$2');
}

export default function Register() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [form, setForm] = useState({ full_name: '', email: '', cpf: '', password: '' });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  async function handleRegister(e: FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.post('/auth/register', form);
      navigate(`/login?${params}`);
    } catch (err) {
      setError(errorMessage(err));
    } finally {
      setLoading(false);
    }
  }

  return (
    <AuthCard icon={UserPlus} title="Criar nova conta" subtitle="Junte-se ao Sentinel ID">
      <form onSubmit={handleRegister} className="space-y-4">
        {error && <Alert>{error}</Alert>}
        <Field label="Nome completo" icon={User} value={form.full_name} onChange={(e) => setForm({ ...form, full_name: e.target.value })} placeholder="Ex: João da Silva" autoComplete="name" required />
        <Field label="CPF" icon={FileText} value={form.cpf} onChange={(e) => setForm({ ...form, cpf: formatCPF(e.target.value) })} placeholder="000.000.000-00" inputMode="numeric" required />
        <Field label="E-mail" icon={Mail} type="email" value={form.email} onChange={(e) => setForm({ ...form, email: e.target.value })} placeholder="joao@email.com" autoComplete="username" required />
        <Field label="Senha" icon={Lock} type="password" value={form.password} onChange={(e) => setForm({ ...form, password: e.target.value })} placeholder="••••••••" autoComplete="new-password" required />

        <PasswordStrength password={form.password} />

        <Button type="submit" disabled={loading || !isStrongPassword(form.password)} className="w-full py-3">
          {loading ? 'Cadastrando...' : <>Criar conta <CheckCircle className="w-5 h-5" /></>}
        </Button>
      </form>
      <p className="mt-6 text-center">
        <Link to={`/login?${params}`} className="text-slate-400 hover:text-white text-sm transition-colors">
          Já tem uma conta? <span className="text-blue-500">Faça login</span>
        </Link>
      </p>
    </AuthCard>
  );
}
