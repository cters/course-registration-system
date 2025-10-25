'use client';

import React, { useState } from 'react';
import Sidebar from '../../../components/Sidebar';
import DocumentTabsContent from '../../../components/DocumentTabsContent';

export default function DocumentTabsPage() {
  const [activeTab, setActiveTab] = useState<string>('document-tabs');
  const [activeSubTab, setActiveSubTab] = useState<string>('');
  const [isModalOpen, setIsModalOpen] = useState(false);

  return (
    <div className="flex h-screen bg-gray-50">
      <Sidebar 
        activeTab={activeTab} 
        setActiveTab={setActiveTab}
        activeSubTab={activeSubTab}
        setActiveSubTab={setActiveSubTab}
        isModalOpen={isModalOpen}
        setIsModalOpen={setIsModalOpen}
      />
      <DocumentTabsContent isModalOpen={isModalOpen} />
    </div>
  );
}
