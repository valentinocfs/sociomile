import { Sidebar } from '../components/layout/Sidebar';
import { TicketDetails } from '../components/ticket/TicketDetails';

function TicketDetailsPage() {
  return (
    <div className="flex h-screen bg-gray-100 overflow-hidden">
      <Sidebar />
      <div className="flex-1 overflow-y-auto">
        <TicketDetails />
      </div>
    </div>
  );
}

export default TicketDetailsPage;
