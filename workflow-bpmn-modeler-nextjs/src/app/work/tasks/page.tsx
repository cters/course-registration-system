'use client';

import React, { useState } from 'react';
import Sidebar from '../../../components/Sidebar';
import WorkContent from '../../../components/WorkContent';

export default function WorkTasksPage() {
  const [activeTab, setActiveTab] = useState<string>('tasks');
  const [activeSubTab, setActiveSubTab] = useState<string>('for-me');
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
      <WorkContent activeTab={activeTab} activeSubTab={activeSubTab} isModalOpen={isModalOpen} />
    </div>
  );
}
