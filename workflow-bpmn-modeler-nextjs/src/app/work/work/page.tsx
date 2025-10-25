'use client';

import React, { useState } from 'react';
import Sidebar from '../../../components/Sidebar';
import WorkContent from '../../../components/WorkContent';

export default function WorkWorkPage() {
  const [activeTab, setActiveTab] = useState<string>('work');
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
