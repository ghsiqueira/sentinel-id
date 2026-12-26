import { NavLink, Outlet, useNavigate } from 'react-router-dom';
import { AppWindow, FileUser, Link2, History, Laptop, Lock, LogOut } from 'lucide-react';
import { logout } from '../services/api';
import { Button } from './ui';

const links = [
  { to: '/dashboard', label: 'Dispositivos', icon: Laptop },
  { to: '/apps', label: 'Apps conectados', icon: Link2 },
  { to: '/security', label: 'Segurança', icon: Lock },
  { to: '/audit-logs', label: 'Histórico', icon: History },
  { to: '/my-data', label: 'Meus dados', icon: FileUser },
  { to: '/applications', label: 'Aplicações', icon: AppWindow },
];

export default function Layout() {
  const navigate = useNavigate();

  async function handleLogout() {
    await logout();
    navigate('/login');
  }

  return (
    <div className="min-h-screen bg-slate-950 text-slate-300 font-sans p-4 md:p-12">
      <div className="max-w-5xl mx-auto space-y-8">
        <header className="flex flex-col md:flex-row justify-between items-start md:items-center bg-slate-900 border border-slate-800 p-6 rounded-2xl shadow-xl gap-4">
          <div className="flex items-center gap-4">
            <img src="/logo.svg" alt="" className="w-14 h-14" />
            <span className="text-2xl font-bold text-white tracking-tight">Sentinel ID</span>
          </div>
          <nav className="flex flex-wrap gap-1">
            {links.map(({ to, label, icon: Icon }) => (
              <NavLink
                key={to}
                to={to}
                className={({ isActive }) =>
                  `flex items-center gap-2 px-3 py-2 rounded-lg text-sm transition-colors ${isActive ? 'bg-blue-500/10 text-blue-400' : 'text-slate-400 hover:text-white'}`}
              >
                <Icon className="w-4 h-4" /> {label}
              </NavLink>
            ))}
          </nav>
          <Button variant="neutral" onClick={handleLogout}><LogOut className="w-4 h-4" /> Sair</Button>
        </header>
        <main><Outlet /></main>
      </div>
    </div>
  );
}
