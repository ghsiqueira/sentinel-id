import { BrowserRouter, Routes, Route, Navigate } from 'react-router-dom';
import Login from './pages/Login';
import LoginQR from './pages/LoginQR';
import Register from './pages/Register';
import ForgotPassword from './pages/ForgotPassword';
import ResetPassword from './pages/ResetPassword';
import Dashboard from './pages/Dashboard';
import AuditLogs from './pages/AuditLogs';
import Security from './pages/Security';
import Applications from './pages/Applications';
import MyData from './pages/MyData';
import Authorize from './pages/Authorize';
import Connect from './pages/Connect';
import ConnectedApps from './pages/ConnectedApps';
import RequireAuth from './components/RequireAuth';
import Layout from './components/Layout';

export default function App() {
  return (
    <BrowserRouter>
      <Routes>
        <Route path="/login" element={<Login />} />
        <Route path="/qr-login" element={<LoginQR />} />
        <Route path="/register" element={<Register />} />
        <Route path="/forgot-password" element={<ForgotPassword />} />
        <Route path="/reset-password" element={<ResetPassword />} />
        <Route element={<RequireAuth />}>
          <Route path="/oauth/authorize" element={<Authorize />} />
          <Route path="/connect" element={<Connect />} />
          <Route element={<Layout />}>
            <Route path="/dashboard" element={<Dashboard />} />
            <Route path="/audit-logs" element={<AuditLogs />} />
            <Route path="/security" element={<Security />} />
            <Route path="/applications" element={<Applications />} />
            <Route path="/apps" element={<ConnectedApps />} />
            <Route path="/my-data" element={<MyData />} />
          </Route>
        </Route>
        <Route path="*" element={<Navigate to="/dashboard" replace />} />
      </Routes>
    </BrowserRouter>
  );
}
