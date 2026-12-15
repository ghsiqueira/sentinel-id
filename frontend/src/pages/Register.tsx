import { useState, type FormEvent } from 'react';
import { Link, useNavigate } from 'react-router-dom';
import { Check, CheckCircle, FileText, Lock, Mail, User, UserPlus, X } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { Alert, AuthCard, Button, Field } from '../components/ui';

const criteria: [string, (password: string) => boolean][] = [
  ['Mínimo 8 caracteres', (p) => p.length >= 8],
  ['Letra maiúscula', (p) => /[A-Z]/.test(p)],
  ['Letra minúscula', (p) => /[a-z]/.test(p)],
  ['Número', (p) => /[0-9]/.test(p)],
  ['Símbolo (!@#)', (p) => /[^A-Za-z0-9\s]/.test(p)],
];

function formatCPF(value: string) {
  return value.replace(/\D/g, '').slice(0, 11)
    .replace(/(\d{3})(\d)/, '$1.$2').replace(/(\d{3})(\d)/, '$1.$2').replace(/(\d{3})(\d{1,2})$/, '$1-$2');
}

export default function Register() {
  const navigate = useNavigate();
  const [form, setForm] = useState({ full_name: '', email: '', cpf: '', password: '' });
  const [error, setError] = useState('');
  const [loading, setLoading] = useState(false);

  const score = criteria.filter(([, test]) => test(form.password)).length;
  const color = score <= 2 ? 'bg-red-500' : score < criteria.length ? 'bg-yellow-500' : 'bg-green-500';

  async function handleRegister(e: FormEvent) {
    e.preventDefault();
    setError('');
    setLoading(true);
    try {
      await api.post('/auth/register', form);
      navigate('/login');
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

        <div className="h-1.5 w-full bg-slate-800 rounded-full overflow-hidden">
          <div className={`h-full transition-all duration-500 ${color}`} style={{ width: `${(score / criteria.length) * 100}%` }} />
        </div>
        <ul className="grid grid-cols-2 gap-2">
          {criteria.map(([label, test]) => {
            const met = test(form.password);
            return (
              <li key={label} className={`flex items-center gap-2 text-xs transition-colors ${met ? 'text-green-400' : 'text-slate-500'}`}>
                {met ? <Check size={12} /> : <X size={12} />} {label}
              </li>
            );
          })}
        </ul>

        <Button type="submit" disabled={loading || score < criteria.length} className="w-full py-3">
          {loading ? 'Cadastrando...' : <>Criar conta <CheckCircle className="w-5 h-5" /></>}
        </Button>
      </form>
      <p className="mt-6 text-center">
        <Link to="/login" className="text-slate-400 hover:text-white text-sm transition-colors">
          Já tem uma conta? <span className="text-blue-500">Faça login</span>
        </Link>
      </p>
    </AuthCard>
  );
}
