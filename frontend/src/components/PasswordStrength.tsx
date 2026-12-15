import { Check, X } from 'lucide-react';
import { criteria } from '../services/password';

export default function PasswordStrength({ password }: { password: string }) {
  const score = criteria.filter(([, test]) => test(password)).length;
  const color = score <= 2 ? 'bg-red-500' : score < criteria.length ? 'bg-yellow-500' : 'bg-green-500';

  return (
    <>
      <div className="h-1.5 w-full bg-slate-800 rounded-full overflow-hidden">
        <div className={`h-full transition-all duration-500 ${color}`} style={{ width: `${(score / criteria.length) * 100}%` }} />
      </div>
      <ul className="grid grid-cols-2 gap-2">
        {criteria.map(([label, test]) => {
          const met = test(password);
          return (
            <li key={label} className={`flex items-center gap-2 text-xs transition-colors ${met ? 'text-green-400' : 'text-slate-500'}`}>
              {met ? <Check size={12} /> : <X size={12} />} {label}
            </li>
          );
        })}
      </ul>
    </>
  );
}
