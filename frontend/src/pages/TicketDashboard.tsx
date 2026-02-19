import { Sidebar } from '../components/layout/Sidebar';
import { TicketList } from '../components/ticket/TicketList';

function TicketDashboard() {
  return (
    <div className="flex h-screen bg-gray-100 overflow-hidden">
      <Sidebar />
      <div className="flex-1 overflow-y-auto">
        <TicketList />
      </div>
    </div>
  );
}

export default TicketDashboard;
