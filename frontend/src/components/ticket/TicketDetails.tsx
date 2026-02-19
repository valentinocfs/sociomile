import { useEffect, useState } from 'react';
import { useParams, useNavigate } from 'react-router-dom';
import api from '../../lib/api';
import { ArrowLeft, Clock, User, CheckCircle, AlertCircle } from 'lucide-react';
import { Button } from '../ui/Button';
import { Card, CardHeader, CardContent, CardTitle } from '../ui/Card';
import { useAuthStore } from '../../store/authStore';

interface Ticket {
  id: string;
  title: string;
  description: string;
  priority: string;
  status: string;
  created_at: string;
  conversation_id: string;
}

export function TicketDetails() {
  const { id } = useParams<{ id: string }>();
  const navigate = useNavigate();
  const [ticket, setTicket] = useState<Ticket | null>(null);
  const [loading, setLoading] = useState(true);
  const [updating, setUpdating] = useState(false);
  const user = useAuthStore((state) => state.user);

  useEffect(() => {
    if (id) fetchTicket();
  }, [id]);

  const fetchTicket = async () => {
    try {
      const res = await api.get(`/tickets/${id}`);
      setTicket(res.data);
    } catch (err) {
      console.error(err);
      alert("Failed to load ticket");
    } finally {
      setLoading(false);
    }
  };

  const handleStatusUpdate = async (newStatus: string) => {
    if (!ticket) return;
    setUpdating(true);
    try {
      await api.patch(`/tickets/${ticket.id}`, { status: newStatus });
      setTicket({ ...ticket, status: newStatus });
      alert("Status updated successfully");
    } catch (err: any) {
      console.error(err);
      alert(`Failed to update status: ${err.response?.data?.error || err.message}`);
    } finally {
      setUpdating(false);
    }
  };

  if (loading) return <div className="p-8">Loading...</div>;
  if (!ticket) return <div className="p-8">Ticket not found</div>;

  const isAdmin = user?.role === 'admin';

  return (
    <div className="p-8 w-full max-w-4xl mx-auto">
      <Button variant="ghost" className="mb-6 pl-0 hover:bg-transparent hover:text-blue-600" onClick={() => navigate('/tickets')}>
        <ArrowLeft className="mr-2" size={20} /> Back to Ticket List
      </Button>

      <Card>
        <CardHeader className="border-b bg-gray-50/50 pb-6">
          <div className="flex justify-between items-start">
            <div>
              <div className="flex items-center gap-3 mb-2">
                <span className={`px-2 py-1 rounded-full text-xs font-bold uppercase ${ticket.priority === 'high' ? 'bg-red-100 text-red-600' :
                    ticket.priority === 'medium' ? 'bg-yellow-100 text-yellow-600' :
                      'bg-blue-100 text-blue-600'
                  }`}>
                  {ticket.priority}
                </span>
                <span className="text-sm text-gray-500 flex items-center">
                  <Clock size={14} className="mr-1" />
                  {new Date(ticket.created_at).toLocaleString()}
                </span>
              </div>
              <CardTitle className="text-2xl">{ticket.title}</CardTitle>
            </div>
            <div className="flex items-center gap-2">
              <div className={`px-3 py-1 rounded-lg text-sm font-medium capitalize flex items-center ${ticket.status === 'resolved' ? 'bg-green-100 text-green-700' : 'bg-gray-100 text-gray-700'
                }`}>
                {ticket.status === 'resolved' ? <CheckCircle size={16} className="mr-1" /> : <AlertCircle size={16} className="mr-1" />}
                {ticket.status}
              </div>
            </div>
          </div>
        </CardHeader>

        <CardContent className="pt-6 space-y-6">
          <div>
            <h3 className="text-sm font-medium text-gray-500 mb-2">Description</h3>
            <p className="text-gray-800 whitespace-pre-wrap leading-relaxed">{ticket.description}</p>
          </div>

          <div className="pt-6 border-t">
            <h3 className="text-sm font-medium text-gray-500 mb-4">Actions</h3>

            {isAdmin ? (
              <div className="flex gap-3">
                <Button
                  variant={ticket.status === 'open' ? 'secondary' : 'outline'}
                  onClick={() => handleStatusUpdate('open')}
                  disabled={updating || ticket.status === 'open'}
                >
                  Mark as Open
                </Button>
                <Button
                  variant={ticket.status === 'in_progress' ? 'secondary' : 'outline'}
                  onClick={() => handleStatusUpdate('in_progress')}
                  disabled={updating || ticket.status === 'in_progress'}
                >
                  Mark as In Progress
                </Button>
                <Button
                  className="bg-green-600 hover:bg-green-700 text-white"
                  onClick={() => handleStatusUpdate('resolved')}
                  disabled={updating || ticket.status === 'resolved'}
                >
                  <CheckCircle size={16} className="mr-2" />
                  Resolve Ticket
                </Button>
              </div>
            ) : (
              <p className="text-sm text-gray-400 italic">Only administrators can update ticket status.</p>
            )}
          </div>
        </CardContent>
      </Card>
    </div>
  );
}
