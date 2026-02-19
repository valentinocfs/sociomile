import { LayoutDashboard, MessageSquare, Ticket, Settings, LogOut } from 'lucide-react';
import { useAuthStore } from '../../store/authStore';
import { useNavigate, Link, useLocation } from 'react-router-dom';

export function Sidebar() {
  const logout = useAuthStore((state) => state.logout);
  const user = useAuthStore((state) => state.user);
  const navigate = useNavigate();
  const location = useLocation();

  const handleLogout = () => {
    logout();
    navigate('/login');
  };

  const isActive = (path: string) => location.pathname === path;

  return (
    <aside className="w-64 bg-white border-r h-full flex flex-col">
      <div className="p-6 border-b">
        <h1 className="text-2xl font-bold text-blue-600">Sociomile</h1>
      </div>

      <nav className="flex-1 p-4 space-y-2">
        <Link to="/" className={`flex items-center space-x-3 px-4 py-3 rounded-lg font-medium transition-colors ${isActive('/') ? 'bg-blue-50 text-blue-600' : 'text-gray-600 hover:bg-gray-50'}`}>
          <MessageSquare size={20} />
          <span>Inbox</span>
        </Link>
        <Link to="/tickets" className={`flex items-center space-x-3 px-4 py-3 rounded-lg font-medium transition-colors ${isActive('/tickets') ? 'bg-blue-50 text-blue-600' : 'text-gray-600 hover:bg-gray-50'}`}>
          <Ticket size={20} />
          <span>Tickets</span>
        </Link>
        <Link to="/analytics" className={`flex items-center space-x-3 px-4 py-3 rounded-lg font-medium transition-colors ${isActive('/analytics') ? 'bg-blue-50 text-blue-600' : 'text-gray-600 hover:bg-gray-50'}`}>
          <LayoutDashboard size={20} />
          <span>Analytics</span>
        </Link>
      </nav>

      <div className="p-4 border-t bg-gray-50/50">
        <div className="flex items-center space-x-3 mb-4 px-2">
          <div className="w-10 h-10 rounded-full bg-blue-100 flex items-center justify-center text-blue-600 font-bold shrink-0">
            {user?.name?.charAt(0) || 'U'}
          </div>
          <div className="overflow-hidden">
            <p className="font-semibold text-sm truncate text-gray-900">{user?.name || 'User'}</p>
            <p className="text-xs text-gray-500 capitalize">{user?.role || 'Agent'}</p>
          </div>
        </div>

        <div className="border-t pt-2">
          <button
            onClick={handleLogout}
            className="flex items-center space-x-3 px-4 py-2 text-sm text-red-600 w-full hover:bg-red-50 rounded-lg transition-colors font-medium"
          >
            <LogOut size={18} />
            <span>Sign Out</span>
          </button>
        </div>
      </div>
    </aside>
  );
}
