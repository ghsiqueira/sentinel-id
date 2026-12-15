import { Navigate, Outlet, useLocation } from 'react-router-dom';
import { loginPath, session } from '../services/session';

export default function RequireAuth() {
  const location = useLocation();
  return session.access() ? <Outlet /> : <Navigate to={loginPath(location)} replace />;
}
