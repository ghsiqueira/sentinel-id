import type { ComponentProps, ReactNode } from 'react';
import { Activity, type LucideIcon } from 'lucide-react';

export function Alert({ children, kind = 'error' }: { children: ReactNode; kind?: 'error' | 'success' }) {
  const colors = kind === 'error'
    ? 'bg-red-500/10 border-red-500/20 text-red-400'
    : 'bg-emerald-500/10 border-emerald-500/20 text-emerald-400';
  return <div role="alert" className={`p-3 border rounded-lg text-sm text-center ${colors}`}>{children}</div>;
}

export function Loading({ children }: { children: ReactNode }) {
  return (
    <div role="status" className="py-24 flex flex-col items-center justify-center text-blue-500 gap-4">
      <Activity className="w-10 h-10 animate-pulse" />
      <p className="font-mono text-sm animate-pulse">{children}</p>
    </div>
  );
}

export function Field({ label, icon: Icon, ...input }: { label: string; icon?: LucideIcon } & ComponentProps<'input'>) {
  return (
    <label className="block">
      <span className="text-xs font-medium text-slate-400 uppercase">{label}</span>
      <span className="relative mt-1 block">
        {Icon && <Icon className="absolute left-3 top-1/2 -translate-y-1/2 text-slate-500 w-5 h-5" />}
        <input
          {...input}
          className={`w-full bg-slate-800 border border-slate-700 text-white rounded-lg py-2.5 pr-4 focus:outline-none focus:ring-2 focus:ring-blue-500 placeholder-slate-500 ${Icon ? 'pl-10' : 'pl-4'}`}
        />
      </span>
    </label>
  );
}

const variants = {
  primary: 'bg-blue-600 hover:bg-blue-500 text-white border-transparent',
  neutral: 'bg-slate-800 hover:bg-slate-700 text-slate-200 border-slate-700',
  danger: 'bg-red-500/10 hover:bg-red-500/20 text-red-400 border-red-500/20',
  success: 'bg-emerald-600/10 hover:bg-emerald-600/20 text-emerald-400 border-emerald-500/20',
};

export function Button({ variant = 'primary', className = '', ...props }: { variant?: keyof typeof variants } & ComponentProps<'button'>) {
  return (
    <button
      type="button"
      {...props}
      className={`inline-flex items-center justify-center gap-2 px-4 py-2.5 rounded-lg border font-semibold transition-colors disabled:opacity-50 disabled:cursor-not-allowed ${variants[variant]} ${className}`}
    />
  );
}

export function Card({ title, icon: Icon, children, action }: { title: string; icon: LucideIcon; children: ReactNode; action?: ReactNode }) {
  return (
    <section className="bg-slate-900 border border-slate-800 rounded-2xl shadow-xl overflow-hidden">
      <div className="p-6 border-b border-slate-800 flex justify-between items-center gap-4">
        <h2 className="text-lg font-bold text-white flex items-center gap-2">
          <Icon className="w-5 h-5 text-blue-500" /> {title}
        </h2>
        {action}
      </div>
      {children}
    </section>
  );
}

export function AuthCard({ icon: Icon, title, subtitle, children }: { icon?: LucideIcon; title: string; subtitle: string; children: ReactNode }) {
  return (
    <main className="min-h-screen bg-slate-950 flex items-center justify-center p-4">
      <div className="bg-slate-900 border border-slate-800 p-8 rounded-2xl shadow-2xl w-full max-w-md">
        <div className="text-center mb-8">
          {Icon ? (
            <div className="inline-flex items-center justify-center w-16 h-16 rounded-full bg-blue-500/10 mb-4">
              <Icon className="w-8 h-8 text-blue-500" />
            </div>
          ) : (
            <img src="/logo.svg" alt="" className="w-24 h-24 mx-auto mb-4" />
          )}
          <h1 className="text-2xl font-bold text-white">{title}</h1>
          <p className="text-slate-400 text-sm mt-2">{subtitle}</p>
        </div>
        {children}
      </div>
    </main>
  );
}
