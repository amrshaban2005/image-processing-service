import { Navigate, Outlet } from 'react-router'
import { isAuthenticated } from '../utils/auth'

export default function ProtectedRoute() {
  return isAuthenticated()
    ? <Outlet />
    : <Navigate to="/login" replace />
}