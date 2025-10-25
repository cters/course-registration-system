'use client';

import React from 'react';
import { Search, FileText, BookOpen } from 'lucide-react';

interface DocumentTabsContentProps {
  isModalOpen?: boolean;
}

const DocumentTabsContent: React.FC<DocumentTabsContentProps> = ({ isModalOpen = false }) => {
  return (
    <div className={`flex-1 bg-white transition-all duration-300 ${
      isModalOpen ? 'blur-sm brightness-75' : ''
    }`}>
      {/* Header */}
      <div className="bg-white border-b border-gray-200 p-6">
        <div className="flex items-center justify-between">
          <div>
            <h1 className="text-2xl font-bold text-gray-900">Document Tabs</h1>
            <p className="text-gray-600 mt-1">Learn how to use Flowable Work effectively</p>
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
        <div className="max-w-4xl mx-auto">
          {/* Welcome Section */}
          <div className="bg-gradient-to-r from-blue-50 to-indigo-50 rounded-lg p-8 mb-8">
            <h2 className="text-3xl font-bold text-gray-900 mb-4">
              Welcome to Flowable Work
            </h2>
            <p className="text-gray-600 text-lg mb-6">
              Learn how to navigate and use the system effectively with our comprehensive guide.
            </p>
            <div className="flex items-center gap-2 text-blue-600">
              <BookOpen className="w-5 h-5" />
              <span className="font-medium">Getting Started Guide</span>
            </div>
          </div>

          {/* Tutorial Sections */}
          <div className="grid grid-cols-1 md:grid-cols-2 gap-6 mb-8">
            <div className="bg-white rounded-lg border border-gray-200 p-6 shadow-sm">
              <div className="flex items-center gap-3 mb-4">
                <div className="w-10 h-10 bg-blue-100 rounded-lg flex items-center justify-center">
                  <FileText className="w-5 h-5 text-blue-600" />
                </div>
                <h3 className="text-lg font-semibold text-gray-900">Navigation Guide</h3>
              </div>
              <p className="text-gray-600 mb-4">
                Learn how to navigate through the different sections of Flowable Work.
              </p>
              <ul className="space-y-2 text-sm text-gray-600">
                <li>• Use the sidebar to switch between Work and Tasks</li>
                <li>• Click on submenu items to filter content</li>
                <li>• Use the search bar to find specific items</li>
              </ul>
            </div>

            <div className="bg-white rounded-lg border border-gray-200 p-6 shadow-sm">
              <div className="flex items-center gap-3 mb-4">
                <div className="w-10 h-10 bg-green-100 rounded-lg flex items-center justify-center">
                  <BookOpen className="w-5 h-5 text-green-600" />
                </div>
                <h3 className="text-lg font-semibold text-gray-900">Creating Items</h3>
              </div>
              <p className="text-gray-600 mb-4">
                Discover how to create new work items and tasks.
              </p>
              <ul className="space-y-2 text-sm text-gray-600">
                <li>• Click "New" to open the creation modal</li>
                <li>• Choose between Work or Tasks</li>
                <li>• Follow the step-by-step creation process</li>
              </ul>
            </div>
          </div>

          {/* Quick Actions */}
          <div className="bg-gray-50 rounded-lg p-6">
            <h3 className="text-lg font-semibold text-gray-900 mb-4">Quick Actions</h3>
            <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
              <button className="bg-white border border-gray-200 rounded-lg p-4 text-left hover:shadow-md transition-shadow">
                <div className="font-medium text-gray-900 mb-1">Start with Work</div>
                <div className="text-sm text-gray-600">Create and manage work items</div>
              </button>
              <button className="bg-white border border-gray-200 rounded-lg p-4 text-left hover:shadow-md transition-shadow">
                <div className="font-medium text-gray-900 mb-1">Manage Tasks</div>
                <div className="text-sm text-gray-600">Track and complete tasks</div>
              </button>
              <button className="bg-white border border-gray-200 rounded-lg p-4 text-left hover:shadow-md transition-shadow">
                <div className="font-medium text-gray-900 mb-1">View Reports</div>
                <div className="text-sm text-gray-600">Analyze your productivity</div>
              </button>
            </div>
          </div>
        </div>
      </div>
    </div>
  );
};

export default DocumentTabsContent;
