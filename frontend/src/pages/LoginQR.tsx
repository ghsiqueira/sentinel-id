import { useCallback, useEffect, useState } from 'react';
import { Link, useNavigate, useSearchParams } from 'react-router-dom';
import QRCode from 'react-qr-code';
import { ArrowLeft, Loader2, QrCode, RefreshCw } from 'lucide-react';
import api, { errorMessage } from '../services/api';
import { safeNext, session } from '../services/session';
import { usePasswordlessPoll, type StartedLogin } from '../hooks/usePasswordlessPoll';
import { Alert, AuthCard, Button } from '../components/ui';

export default function LoginQR() {
  const navigate = useNavigate();
  const [params] = useSearchParams();
  const [request, setRequest] = useState<StartedLogin | null>(null);
  const [error, setError] = useState('');

  const start = useCallback(() => {
    api.post<StartedLogin>('/auth/qr/init')
      .then(({ data }) => { setError(''); setRequest(data); })
      .catch((err) => setError(errorMessage(err)));
  }, []);

  useEffect(start, [start]);

  usePasswordlessPoll(
    request,
    (tokens) => { session.save(tokens); navigate(safeNext(params.get('next')), { replace: true }); },
    (outcome) => { setRequest(null); setError(outcome === 'rejected' ? 'Login negado no celular.' : 'O código expirou.'); },
  );

  return (
    <AuthCard icon={QrCode} title="Login sem senha" subtitle="Abra o app Sentinel Guard no celular de confiança e escaneie o código.">
      <div className="bg-white p-4 rounded-xl w-56 h-56 mx-auto mb-6 flex items-center justify-center">
        {request && <QRCode value={request.request_id} size={192} />}
        {!request && !error && <Loader2 className="animate-spin text-slate-900 w-8 h-8" />}
        {!request && error && (
          <Button onClick={() => { setError(''); start(); }}><RefreshCw size={16} /> Gerar novo</Button>
        )}
      </div>
      {error && <Alert>{error}</Alert>}
      <p className="mt-6 text-center">
        <Link to={`/login?${params}`} className="inline-flex items-center gap-2 text-sm text-slate-400 hover:text-white transition-colors">
          <ArrowLeft size={16} /> Voltar para o login
        </Link>
      </p>
    </AuthCard>
  );
}
