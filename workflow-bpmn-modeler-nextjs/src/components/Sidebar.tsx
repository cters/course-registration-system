'use client';

import React, { useState } from 'react';
import { useRouter } from 'next/navigation';
import { Plus, Briefcase, CheckSquare, FileText } from 'lucide-react';
import CreateModal from './CreateModal';

interface SidebarProps {
  activeTab: string;
  setActiveTab: (tab: string) => void;
  activeSubTab: string;
  setActiveSubTab: (subTab: string) => void;
  isModalOpen?: boolean;
  setIsModalOpen?: (isOpen: boolean) => void;
}

const Sidebar: React.FC<SidebarProps> = ({ 
  activeTab, 
  setActiveTab, 
  activeSubTab, 
  setActiveSubTab,
  isModalOpen = false,
  setIsModalOpen
}) => {
  const router = useRouter();
  const [isCreateModalOpen, setIsCreateModalOpen] = useState(false);

  // Use external modal state if provided, otherwise use internal state
  const modalOpen = setIsModalOpen ? isModalOpen : isCreateModalOpen;
  const setModalOpen = setIsModalOpen || setIsCreateModalOpen;
  const workSubOptions = [
    { id: 'for-me', label: 'For me' },
    { id: 'created-by-me', label: 'Created by me' },
    { id: 'open', label: 'Open' },
    { id: 'completed', label: 'Completed' },
    { id: 'all', label: 'All' },
    { id: 'create-new', label: 'Create new', isAction: true }
  ];

  const tasksSubOptions = [
    { id: 'for-me', label: 'For me' },
    { id: 'unassigned', label: 'Unassigned' },
    { id: 'open', label: 'Open' },
    { id: 'completed', label: 'Completed' },
    { id: 'all', label: 'All' },
    { id: 'create-new', label: 'Create new', isAction: true }
  ];

  const handleTabClick = (tab: string) => {
    setActiveTab(tab);
    // Reset sub tab when switching main tabs
    if (tab === 'work') {
      setActiveSubTab('for-me');
      router.push('/work/work');
    } else if (tab === 'tasks') {
      setActiveSubTab('for-me');
      router.push('/work/tasks');
    } else if (tab === 'document-tabs') {
      setActiveSubTab('');
      router.push('/work/document-tabs');
    }
  };

  const handleSubTabClick = (subTab: string) => {
    setActiveSubTab(subTab);
  };

  const handleNewClick = () => {
    setModalOpen(true);
  };

  const handleCreateWork = () => {
    setModalOpen(false);
    // Navigate to work creation or show work creation form
    console.log('Creating new work item');
  };

  const handleCreateTask = () => {
    setModalOpen(false);
    // Navigate to task creation or show task creation form
    console.log('Creating new task');
  };

  const getSubOptions = () => {
    if (activeTab === 'work') return workSubOptions;
    if (activeTab === 'tasks') return tasksSubOptions;
    return [];
  };

  return (
    <div className="w-80 bg-slate-800 text-white flex flex-col h-full">
      {/* Header */}
      <div className="p-6 border-b border-slate-700">
        <h1 className="text-xl font-semibold">Flowable WORK</h1>
        <button 
          onClick={handleNewClick}
          className={`mt-4 flex items-center gap-2 text-sm transition-all duration-200 ${
            modalOpen 
              ? 'text-white bg-slate-600 px-3 py-2 rounded-lg' 
              : 'text-gray-300 hover:text-white hover:bg-slate-700 px-3 py-2 rounded-lg'
          }`}
        >
          <Plus className="w-4 h-4" />
          New
        </button>
      </div>

      {/* Navigation */}
      <div className="flex-1">
        {/* Document Tabs Tab */}
        <div className="border-b border-slate-700">
          <button
            onClick={() => handleTabClick('document-tabs')}
            className={`w-full flex items-center gap-3 px-6 py-4 text-left hover:bg-slate-700 transition-colors ${
              activeTab === 'document-tabs' ? 'bg-slate-700' : ''
            }`}
          >
            <FileText className="w-5 h-5" />
            <span className="font-medium">Document tabs</span>
          </button>
        </div>

        {/* Work Tab */}
        <div className="border-b border-slate-700">
          <button
            onClick={() => handleTabClick('work')}
            className={`w-full flex items-center gap-3 px-6 py-4 text-left hover:bg-slate-700 transition-colors ${
              activeTab === 'work' ? 'bg-slate-700' : ''
            }`}
          >
            <Briefcase className="w-5 h-5" />
            <span className="font-medium">Work</span>
          </button>
          
          {/* Work Submenu */}
          {activeTab === 'work' && (
            <div className="bg-slate-900">
              {workSubOptions.map((option) => (
                <button
                  key={option.id}
                  onClick={() => handleSubTabClick(option.id)}
                  className={`w-full flex items-center px-6 py-3 text-left hover:bg-slate-800 transition-colors ${
                    activeSubTab === option.id ? 'bg-slate-800 border-l-4 border-red-500' : ''
                  } ${option.isAction ? 'text-red-400' : 'text-white'}`}
                >
                  {activeSubTab === option.id && (
                    <div className="w-1 h-4 bg-red-500 mr-3"></div>
                  )}
                  <span className={option.isAction ? 'text-red-400' : 'text-white'}>
                    {option.label}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>

        {/* Tasks Tab */}
        <div className="border-b border-slate-700">
          <button
            onClick={() => handleTabClick('tasks')}
            className={`w-full flex items-center gap-3 px-6 py-4 text-left hover:bg-slate-700 transition-colors ${
              activeTab === 'tasks' ? 'bg-slate-700' : ''
            }`}
          >
            <CheckSquare className="w-5 h-5" />
            <span className="font-medium">Tasks</span>
          </button>
          
          {/* Tasks Submenu */}
          {activeTab === 'tasks' && (
            <div className="bg-slate-900">
              {tasksSubOptions.map((option) => (
                <button
                  key={option.id}
                  onClick={() => handleSubTabClick(option.id)}
                  className={`w-full flex items-center px-6 py-3 text-left hover:bg-slate-800 transition-colors ${
                    activeSubTab === option.id ? 'bg-slate-800 border-l-4 border-red-500' : ''
                  } ${option.isAction ? 'text-red-400' : 'text-white'}`}
                >
                  {activeSubTab === option.id && (
                    <div className="w-1 h-4 bg-red-500 mr-3"></div>
                  )}
                  <span className={option.isAction ? 'text-red-400' : 'text-white'}>
                    {option.label}
                  </span>
                </button>
              ))}
            </div>
          )}
        </div>
      </div>

      {/* Create Modal */}
      <CreateModal
        isOpen={modalOpen}
        onClose={() => setModalOpen(false)}
        onCreateWork={handleCreateWork}
        onCreateTask={handleCreateTask}
      />
    </div>
  );
};

export default Sidebar;
