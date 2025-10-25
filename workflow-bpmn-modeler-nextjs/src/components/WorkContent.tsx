'use client';

import React from 'react';
import { Search } from 'lucide-react';

interface WorkContentProps {
  activeTab: string;
  activeSubTab: string;
  isModalOpen?: boolean;
}

const WorkContent: React.FC<WorkContentProps> = ({ activeTab, activeSubTab, isModalOpen = false }) => {
  const getContentTitle = () => {
    if (activeTab === 'work') {
      switch (activeSubTab) {
        case 'for-me':
          return 'Work - For me';
        case 'created-by-me':
          return 'Work - Created by me';
        case 'open':
          return 'Work - Open';
        case 'completed':
          return 'Work - Completed';
        case 'all':
          return 'Work - All';
        case 'create-new':
          return 'Create New Work';
        default:
          return 'Work';
      }
    } else if (activeTab === 'tasks') {
      switch (activeSubTab) {
        case 'for-me':
          return 'Tasks - For me';
        case 'unassigned':
          return 'Tasks - Unassigned';
        case 'open':
          return 'Tasks - Open';
        case 'completed':
          return 'Tasks - Completed';
        case 'all':
          return 'Tasks - All';
        case 'create-new':
          return 'Create New Task';
        default:
          return 'Tasks';
      }
    }
    return 'Work';
  };

  const getContentDescription = () => {
    if (activeTab === 'work') {
      switch (activeSubTab) {
        case 'for-me':
          return 'Work items assigned to you';
        case 'created-by-me':
          return 'Work items you have created';
        case 'open':
          return 'Open work items';
        case 'completed':
          return 'Completed work items';
        case 'all':
          return 'All work items';
        case 'create-new':
          return 'Create a new work item';
        default:
          return 'Manage your work items';
      }
    } else if (activeTab === 'tasks') {
      switch (activeSubTab) {
        case 'for-me':
          return 'Tasks assigned to you';
        case 'unassigned':
          return 'Unassigned tasks';
        case 'open':
          return 'Open tasks';
        case 'completed':
          return 'Completed tasks';
        case 'all':
          return 'All tasks';
        case 'create-new':
          return 'Create a new task';
        default:
          return 'Manage your tasks';
      }
    }
    return 'Manage your work and tasks';
  };

  return (
    <div className={`flex-1 bg-white transition-all duration-300 ${
      isModalOpen ? 'blur-sm opacity-90' : ''
    }`}>
      {/* Header */}
      <div className="bg-white border-b border-gray-200 p-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">{getContentTitle()}</h1>
            <p className="text-gray-600 mt-1">{getContentDescription()}</p>
          </div>
          <div className="flex items-center gap-4">
            <div className="relative">
              <Search className="absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400 w-4 h-4" />
              <input
                type="text"
                placeholder="Search for processes, tasks and more"
                className="pl-10 pr-4 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent w-80"
              />
              <span className="absolute right-3 top-1/2 transform -translate-y-1/2 text-gray-400 text-sm">
                Ctrl K
              </span>
            </div>
            <button className="bg-red-500 text-white px-4 py-2 rounded-lg hover:bg-red-600 transition-colors">
              ON
            </button>
          </div>
        </div>
      </div>

      {/* Main Content */}
      <div className="p-6">
        <div className="bg-gray-50 rounded-lg p-8 text-center">
          <div className="max-w-2xl mx-auto">
            <h2 className="text-3xl font-bold text-gray-900 mb-4">
              Welcome to Flowable Work
            </h2>
            <p className="text-gray-600 text-lg mb-6">
              {getContentDescription()}
            </p>
            <div className="bg-white rounded-lg p-6 shadow-sm">
              <p className="text-gray-700">
                This is the content area for <strong>{getContentTitle()}</strong>. 
                Here you can manage your work items and tasks efficiently.
              </p>
              {activeSubTab === 'create-new' && (
                <div className="mt-4">
                  <button className="bg-blue-500 text-white px-6 py-2 rounded-lg hover:bg-blue-600 transition-colors">
                    Start Creating
                  </button>
                </div>
              )}
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default WorkContent;
