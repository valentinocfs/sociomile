import { useEffect, useState, useRef } from 'react';
import api from '../../lib/api';
import { useAuthStore } from '../../store/authStore';
import { Send, MoreVertical, CheckCircle, AlertCircle } from 'lucide-react';
import { Button } from '../ui/Button';
import { Input } from '../ui/Input';

interface Message {
  id: string;
  sender_type: "customer" | "agent" | "system";
  content: string;
  created_at: string;
}

interface ChatWindowProps {
  conversationId: string | null;
}

export function ChatWindow({ conversationId }: ChatWindowProps) {
  const [messages, setMessages] = useState<Message[]>([]);
  const [newMessage, setNewMessage] = useState('');
  const [loading, setLoading] = useState(false);
  const [conversation, setConversation] = useState<any>(null);
  const messagesEndRef = useRef<HTMLDivElement>(null);
  const user = useAuthStore((state) => state.user);

  const fetchMessages = async () => {
    if (!conversationId) return;
    setLoading(true);
    try {
      const res = await api.get(`/conversations/${conversationId}/messages`);
      setMessages(res.data || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  useEffect(() => {
    fetchMessages();
    const interval = setInterval(fetchMessages, 5000);
    return () => clearInterval(interval);
  }, [conversationId]);

  useEffect(() => {
    messagesEndRef.current?.scrollIntoView({ behavior: 'smooth' });
  }, [messages]);

  const handleSend = async (e: React.FormEvent) => {
    e.preventDefault();
    if (!newMessage.trim() || !conversationId) return;

    try {
      await api.post(`/conversations/${conversationId}/reply`, { content: newMessage });
      setNewMessage('');
      fetchMessages();
      fetchDetails();
    } catch (err) {
      console.error("Failed to send", err);
    }
  };

  const handleEscalate = async () => {
    if (!conversationId) return;

    const title = window.prompt("Enter ticket title:", "Escalated from Chat");
    if (!title) return;

    const description = window.prompt("Enter description:", "Conversation escalated to ticket");
    if (!description) return;

    const user = useAuthStore.getState().user;
    const tenantIdParam = user?.tenant_id ? `?tenant_id=${user.tenant_id}` : '';

    try {
      await api.post(`/tickets${tenantIdParam}`, {
        conversation_id: conversationId,
        title: title,
        description: description,
        priority: "high"
      });
      alert("Ticket created successfully!");
    } catch (err: any) {
      console.error(err);
      alert(`Failed to create ticket: ${err.response?.data?.error || err.message}`);
    }
  };

  const fetchDetails = async () => {
    if (!conversationId) return;
    try {
      const res = await api.get(`/conversations/${conversationId}`);
      setConversation(res.data);
    } catch (err) {
      console.error("Failed to fetch conversation details", err);
    }
  };

  const handleClose = async () => {
    if (!conversationId || !window.confirm("Are you sure you want to close this conversation?")) return;
    try {
      await api.post(`/conversations/${conversationId}/close`);
      fetchDetails();
      alert("Conversation closed successfully!");
    } catch (err) {
      console.error("Failed to close conversation", err);
      alert("Failed to close conversation");
    }
  };

  useEffect(() => {
    if (conversationId) {
      fetchDetails();
    }
  }, [conversationId]);

  if (!conversationId) {
    return (
      <div className="flex-1 flex items-center justify-center bg-gray-50 text-gray-400">
        <p>Select a conversation to start chatting</p>
      </div>
    );
  }

  return (
    <div className="flex-1 flex flex-col h-full bg-white relative">
      <header className="px-6 py-4 border-b flex justify-between items-center bg-white shadow-sm z-10">
        <div>
          <h2 className="font-bold text-lg">Customer</h2>
          <div className="flex items-center gap-2 text-xs">
            <span className={`flex items-center gap-1 ${conversation?.status === 'closed' ? 'text-gray-500' : 'text-green-600'}`}>
              <div className={`w-2 h-2 rounded-full mt-1  ${conversation?.status === 'closed' ? 'bg-gray-500' : 'bg-green-500'}`}></div>
              {conversation?.status.charAt(0).toUpperCase() + conversation?.status.slice(1) || 'Loading...'}
            </span>
          </div>
        </div>
        <div className="flex items-center gap-2">
          {user?.role !== 'admin' && conversation?.status !== 'closed' && (
            <>
              <Button variant="outline" size="sm" onClick={handleClose} className="text-red-600 border-red-200 hover:bg-red-50">
                <CheckCircle size={16} className="mr-2" /> Close
              </Button>
              <Button variant="outline" size="sm" onClick={handleEscalate}>
                <AlertCircle size={16} className="mr-2" /> Escalate
              </Button>
            </>
          )}
          <Button variant="ghost" size="icon">
            <MoreVertical size={20} />
          </Button>
        </div>
      </header>

      <div className="flex-1 overflow-y-auto p-6 bg-gray-50 space-y-4">
        {messages.map((msg) => (
          <div
            key={msg.id}
            className={`flex ${msg.sender_type === 'agent' ? 'justify-end' : 'justify-start'}`}
          >
            <div
              className={`max-w-[70%] rounded-2xl px-4 py-3 shadow-sm ${msg.sender_type === 'agent'
                ? 'bg-blue-600 text-white rounded-br-none'
                : 'bg-white text-gray-800 rounded-bl-none border'
                }`}
            >
              <p className="text-sm">{msg.content}</p>
              <span className={`text-[10px] mt-1 block opacity-70 ${msg.sender_type === 'agent' ? 'text-blue-100' : 'text-gray-400'}`}>
                {new Date(msg.created_at).toLocaleTimeString([], { hour: '2-digit', minute: '2-digit' })}
              </span>
            </div>
          </div>
        ))}
        <div ref={messagesEndRef} />
      </div>

      <div className="p-4 bg-white border-t">
        <form onSubmit={handleSend} className="flex gap-3">
          <Input
            className="flex-1"
            placeholder="Type your message..."
            value={newMessage}
            onChange={(e) => setNewMessage(e.target.value)}
          />
          <Button type="submit" disabled={!newMessage.trim()}>
            <Send size={18} />
          </Button>
        </form>
      </div>
    </div>
  );
}
