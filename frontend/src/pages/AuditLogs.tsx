import { useEffect, useState } from 'react';
import { AlertTriangle, Clock, History, Shield } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { describeDevice } from '../services/device';
import { Alert, Card, Loading } from '../components/ui';

interface AuditLog {
  id: string;
  action: string;
  ip_address: string;
  user_agent: string;
  created_at: string;
}

const labels: Record<string, string> = {
  REGISTERED: 'Conta criada',
  LOGIN_SUCCESS: 'Login com senha',
  LOGIN_MFA_SUCCESS: 'Login com senha e segundo fator',
  LOGIN_QR_SUCCESS: 'Login por QR Code',
  LOGIN_PROMPT_SUCCESS: 'Login aprovado pelo celular',
  LOGIN_PASSKEY_SUCCESS: 'Login com passkey',
  LOGIN_PASSKEY_FAILED: 'Passkey recusada',
  LOGIN_FAILED: 'Senha incorreta',
  MFA_FAILED: 'Segundo fator incorreto',
  LOGIN_APPROVED: 'Login liberado no celular',
  LOGIN_REJECTED: 'Login negado no celular',
  LOGIN_APPROVAL_FAILED: 'Aprovação recusada: aparelho não confiável',
  REFRESH_TOKEN_REUSED: 'Token copiado detectado: sessão derrubada',
  RECOVERY_CODE_USED: 'Código de recuperação usado',
  LOGOUT: 'Saída da conta',
  SESSION_REVOKED: 'Dispositivo desconectado',
  KILL_SWITCH_ACTIVATED: 'Todos os dispositivos desconectados',
  PASSWORD_RESET_REQUESTED: 'Recuperação de senha pedida',
  PASSWORD_RESET: 'Senha redefinida',
  TRUSTED_DEVICE_SET: 'Celular de confiança cadastrado',
  TRUSTED_DEVICE_REMOVED: 'Celular de confiança removido',
  PASSKEY_ADDED: 'Passkey cadastrada',
  PASSKEY_REMOVED: 'Passkey removida',
  MFA_ENABLED: 'Verificação em duas etapas ativada',
  MFA_DISABLED: 'Verificação em duas etapas desativada',
  APP_CREATED: 'Aplicação criada',
  APP_DELETED: 'Aplicação excluída',
  APP_SECRET_ROTATED: 'Segredo de aplicação trocado',
  APP_AUTHORIZED: 'Acesso concedido a uma aplicação',
  APP_DISCONNECTED: 'App desconectado',
};

const isAlert = (action: string) => /FAILED|REJECTED|REUSED|KILL_SWITCH|DISABLED/.test(action);

export default function AuditLogs() {
  const [logs, setLogs] = useState<AuditLog[] | null>(null);
  const [error, setError] = useState('');

  useEffect(() => {
    api.get<AuditLog[]>('/users/audit-logs')
      .then(({ data }) => setLogs(data))
      .catch((err) => setError(errorMessage(err)));
  }, []);

  if (error) return <Alert>{error}</Alert>;
  if (!logs) return <Loading>Carregando histórico...</Loading>;

  return (
    <Card title="Histórico de segurança" icon={History}>
      {logs.length === 0 && <p className="p-12 text-center text-slate-500">Nenhum registro de atividade encontrado.</p>}
      <ul className="divide-y divide-slate-800">
        {logs.map((log) => (
          <li key={log.id} className="p-4 hover:bg-slate-800/30 transition-colors flex flex-col sm:flex-row justify-between gap-4">
            <div className="flex items-start gap-4">
              <div className="p-2 rounded-lg bg-slate-950 border border-slate-800 mt-1">
                {isAlert(log.action) ? <AlertTriangle size={20} className="text-red-500" /> : <Shield size={20} className="text-green-500" />}
              </div>
              <div>
                <p className={`font-semibold text-sm ${isAlert(log.action) ? 'text-red-400' : 'text-slate-100'}`}>{labels[log.action] ?? log.action}</p>
                <p className="text-xs text-slate-400 mt-1" title={log.user_agent}>{describeDevice(log.user_agent).name} · {log.ip_address}</p>
              </div>
            </div>
            <div className="flex items-center gap-2 text-xs text-slate-400 font-mono self-start sm:self-center">
              <Clock size={12} /> {new Date(log.created_at).toLocaleString('pt-BR')}
            </div>
          </li>
        ))}
      </ul>
    </Card>
  );
}
