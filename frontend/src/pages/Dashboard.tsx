import { useState } from 'react';
import { Sidebar } from '../components/layout/Sidebar';
import { ConversationList } from '../components/dashboard/ConversationList';
import { ChatWindow } from '../components/dashboard/ChatWindow';

function Dashboard() {
  const [selectedConversationId, setSelectedConversationId] = useState<string | null>(null);

  return (
    <div className="flex h-screen bg-gray-100 overflow-hidden">
      <Sidebar />
      <ConversationList
        onSelectConversation={setSelectedConversationId}
        selectedId={selectedConversationId}
      />
      <ChatWindow conversationId={selectedConversationId} />
    </div>
  );
}

export default Dashboard;
