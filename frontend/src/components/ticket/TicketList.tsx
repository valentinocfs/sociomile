import { useEffect, useState } from 'react';
import { useNavigate } from 'react-router-dom';
import api from '../../lib/api';
import { Badge, Clock, Users, AlertCircle } from 'lucide-react';
import { Card, CardHeader, CardContent, CardTitle } from '../ui/Card';

interface Ticket {
  id: string;
  title: string;
  description: string;
  priority: string;
  status: string;
  created_at: string;
}

export function TicketList() {
  const navigate = useNavigate();
  const [tickets, setTickets] = useState<Ticket[]>([]);
  const [loading, setLoading] = useState(false);

  useEffect(() => {
    fetchTickets();
  }, []);

  const fetchTickets = async () => {
    setLoading(true);
    try {
      const res = await api.get('/tickets');
      setTickets(res.data || []);
    } catch (err) {
      console.error(err);
    } finally {
      setLoading(false);
    }
  };

  const getPriorityColor = (p: string) => {
    switch (p) {
      case 'high': return 'text-red-600 bg-red-100';
      case 'medium': return 'text-yellow-600 bg-yellow-100';
      default: return 'text-blue-600 bg-blue-100';
    }
  };

  return (
    <div className="p-8 w-full max-w-6xl mx-auto">
      <div className="flex justify-between items-center mb-6">
        <h2 className="text-2xl font-bold">Tickets</h2>
        <button onClick={fetchTickets} className="text-blue-600 hover:underline">Refresh</button>
      </div>

      <div className="grid grid-cols-1 md:grid-cols-2 lg:grid-cols-3 gap-6">
        {loading ? <p>Loading...</p> : tickets.map((ticket) => (
          <Card key={ticket.id} className="hover:shadow-lg transition-shadow border-t-4 border-t-blue-500">
            <CardHeader className="pb-2">
              <div className="flex justify-between items-start">
                <span className={`text-xs font-bold px-2 py-1 rounded-full uppercase ${getPriorityColor(ticket.priority)}`}>
                  {ticket.priority}
                </span>
                <span className="text-xs text-gray-400">{new Date(ticket.created_at).toLocaleDateString()}</span>
              </div>
              <CardTitle className="text-lg mt-2">{ticket.title}</CardTitle>
            </CardHeader>
            <CardContent>
              <p className="text-gray-600 text-sm mb-4 line-clamp-3">{ticket.description}</p>
              <div className="flex justify-between items-center pt-4 border-t">
                <span className="flex items-center text-sm text-gray-500">
                  <Clock size={16} className="mr-1" /> {ticket.status}
                </span>
                <button
                  className="text-blue-600 text-sm font-medium hover:text-blue-800"
                  onClick={() => navigate(`/tickets/${ticket.id}`)}
                >
                  View Details
                </button>
              </div>
            </CardContent>
          </Card>
        ))}
        {!loading && tickets.length === 0 && (
          <div className="col-span-3 text-center py-12 text-gray-400">
            <AlertCircle size={48} className="mx-auto mb-4 opacity-50" />
            <p>No tickets found</p>
          </div>
        )}
      </div>
    </div>
  );
}
