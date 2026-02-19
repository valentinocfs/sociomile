import { useEffect, useState } from 'react';
import api from '../../lib/api';
import { useAuthStore } from '../../store/authStore';
import { MessageSquare, RefreshCw } from 'lucide-react';
import { cn } from '../../lib/utils';

interface Conversation {
  id: string;
  customer_id: string;
  status: 'open' | 'assigned' | 'closed';
  created_at: string;
}

interface ConversationListProps {
  onSelectConversation: (id: string) => void;
  selectedId: string | null;
}

export function ConversationList({ onSelectConversation, selectedId }: ConversationListProps) {
  const [conversations, setConversations] = useState<Conversation[]>([]);
  const [loading, setLoading] = useState(false);
  const [statusFilter, setStatusFilter] = useState('all');
  const [myChatsOnly, setMyChatsOnly] = useState(false);
  const [page, setPage] = useState(1);
  const user = useAuthStore((state) => state.user);
  const conversationStatus = {
    open: 'bg-green-100 text-green-700',
    assigned: 'bg-blue-100 text-blue-700',
    closed: 'bg-red-100 text-red-700'
  }

  const fetchConversations = async () => {
    setLoading(true);
    try {
      const params = new URLSearchParams();
      if (user?.tenant_id) params.append('tenant_id', user.tenant_id);
      if (statusFilter !== 'all') params.append('status', statusFilter);
      if (myChatsOnly && user?.id) params.append('assigned_agent_id', user.id);
      params.append('page', page.toString());
      params.append('limit', '20');

      const res = await api.get(`/conversations?${params.toString()}`);
      setConversations(res.data || []);
    } catch (err) {
      console.error("Failed to fetch conversations", err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchConversations();
  }, [statusFilter, myChatsOnly, page]);

  return (
    <div className="w-80 border-r bg-white h-full flex flex-col">
      <div className="p-4 border-b flex justify-between items-center bg-gray-50">
        <h2 className="font-semibold text-lg">Inbox</h2>
        <button onClick={fetchConversations} className="p-2 hover:bg-gray-200 rounded-full" title="Refresh">
          <RefreshCw size={16} className={loading ? "animate-spin" : ""} />
        </button>
      </div>

      <div className="px-4 py-2 border-b bg-gray-50 flex flex-col gap-2">
        <select
          value={statusFilter}
          onChange={(e) => { setStatusFilter(e.target.value); setPage(1); }}
          className="w-full border rounded px-2 py-1 text-sm bg-white"
        >
          <option value="all">All Status</option>
          <option value="open">Open</option>
          <option value="assigned">Assigned</option>
          <option value="closed">Closed</option>
        </select>
        <label className="flex items-center gap-2 text-sm text-gray-700 cursor-pointer select-none">
          <input
            type="checkbox"
            checked={myChatsOnly}
            onChange={(e) => { setMyChatsOnly(e.target.checked); setPage(1); }}
            className="rounded border-gray-300 text-blue-600 focus:ring-blue-500"
          />
          Show only assigned to me
        </label>
      </div>

      <div className="flex-1 overflow-y-auto">
        {conversations.length === 0 && !loading ? (
          <div className="p-8 text-center text-gray-500">
            <MessageSquare className="mx-auto mb-2 opacity-50" size={32} />
            <p>No conversations found.</p>
          </div>
        ) : (
          conversations.map((conv) => (
            <div
              key={conv.id}
              onClick={() => onSelectConversation(conv.id)}
              className={cn(
                "p-4 border-b cursor-pointer hover:bg-blue-50 transition-colors",
                selectedId === conv.id ? "bg-blue-50 border-l-4 border-blue-600" : ""
              )}
            >
              <div className="flex justify-between items-start mb-1">
                <h3 className="font-semibold text-sm truncate w-32">Customer {conv.customer_id.substring(0, 6)}...</h3>
                <span className="text-xs text-gray-500">{new Date(conv.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}</span>
              </div>
              <div className="flex justify-between items-center mt-1">
                <span className={`text-[10px] font-bold px-2 py-0.5 rounded-full uppercase ${conversationStatus[conv.status]}`}>
                  {conv.status}
                </span>
              </div>
            </div>
          ))
        )}
      </div>

      <div className="p-3 border-t bg-gray-50 flex justify-between items-center text-sm">
        <button
          onClick={() => setPage(p => Math.max(1, p - 1))}
          disabled={page <= 1}
          className="px-2 py-1 bg-white border rounded disabled:opacity-50 hover:bg-gray-100"
        >
          Prev
        </button>
        <span className="text-gray-600 font-medium">Page {page}</span>
        <button
          onClick={() => setPage(p => p + 1)}
          disabled={conversations.length < 20}
          className="px-2 py-1 bg-white border rounded disabled:opacity-50 hover:bg-gray-100"
        >
          Next
        </button>
      </div>
    </div>
  );
}
