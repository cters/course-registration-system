'use client';

import React, { useEffect, useState } from 'react';
import { X, Inbox, CheckSquare, Search, ArrowLeft, FileText, Workflow, Users, Settings, Calendar, User } from 'lucide-react';
import { useDeployment } from '@/shared/hooks/useDeployment';

interface CreateModalProps {
  isOpen: boolean;
  onClose: () => void;
  onCreateWork: () => void;
  onCreateTask: () => void;
}

const CreateModal: React.FC<CreateModalProps> = ({
  isOpen,
  onClose,
  onCreateWork,
  onCreateTask
}) => {
  const [isVisible, setIsVisible] = useState(false);
  const [shouldRender, setShouldRender] = useState(false);
  const [selectedOption, setSelectedOption] = useState<'main' | 'work' | 'task'>('main');
  const [searchQuery, setSearchQuery] = useState('');
  
  // Task form state
  const [taskForm, setTaskForm] = useState({
    name: '',
    assignee: '',
    dueDate: '',
    description: ''
  });
  const [formErrors, setFormErrors] = useState<Record<string, string>>({});
  const [isSubmitting, setIsSubmitting] = useState(false);

  // Mock users data - in a real app, this would come from an API
  const users = [
    { id: '1', name: 'John Doe', email: 'john@example.com' },
    { id: '2', name: 'Jane Smith', email: 'jane@example.com' },
    { id: '3', name: 'Mike Johnson', email: 'mike@example.com' },
    { id: '4', name: 'Sarah Wilson', email: 'sarah@example.com' }
  ];

  // Use deployment hook to get real deployment data
  const { deployments, loading: deploymentLoading, error: deploymentError, listDeployments } = useDeployment();

  // Function to get icon based on deployment category or name
  const getDeploymentIcon = (deployment: any) => {
    const name = deployment.name?.toLowerCase() || '';
    const category = deployment.category?.toLowerCase() || '';
    
    if (name.includes('onboard') || name.includes('employee') || name.includes('user')) {
      return Users;
    } else if (name.includes('leave') || name.includes('request') || name.includes('approval')) {
      return FileText;
    } else if (name.includes('purchase') || name.includes('order') || name.includes('workflow')) {
      return Workflow;
    } else if (name.includes('config') || name.includes('setting') || name.includes('admin')) {
      return Settings;
    } else {
      return Workflow; // Default icon
    }
  };

  // Transform deployments to process format
  const processes = deployments.map(deployment => ({
    id: deployment.id,
    name: deployment.name,
    icon: getDeploymentIcon(deployment),
    description: `Deployed on ${new Date(deployment.deploymentTime).toLocaleDateString()} • Category: ${deployment.category || 'General'}`
  }));

  // Filter processes based on search query
  const filteredProcesses = processes.filter(process =>
    process.name.toLowerCase().includes(searchQuery.toLowerCase()) ||
    process.description.toLowerCase().includes(searchQuery.toLowerCase())
  );

  useEffect(() => {
    if (isOpen) {
      setShouldRender(true);
      setSelectedOption('main');
      setSearchQuery('');
      // Small delay to ensure DOM is ready
      const timer = setTimeout(() => setIsVisible(true), 10);
      document.body.style.overflow = 'hidden';
      return () => clearTimeout(timer);
    } else {
      setIsVisible(false);
      const timer = setTimeout(() => setShouldRender(false), 300);
      document.body.style.overflow = '';
      return () => clearTimeout(timer);
    }
  }, [isOpen]);

  // Load deployments when work option is selected
  useEffect(() => {
    if (selectedOption === 'work' && deployments.length === 0 && !deploymentLoading) {
      listDeployments();
    }
  }, [selectedOption, deployments.length, deploymentLoading, listDeployments]);

  // Form validation
  const validateForm = () => {
    const errors: Record<string, string> = {};
    
    if (!taskForm.name.trim()) {
      errors.name = 'Field must not be empty';
    }
    
    setFormErrors(errors);
    return Object.keys(errors).length === 0;
  };

  // Form handlers
  const handleInputChange = (field: string, value: string) => {
    setTaskForm(prev => ({ ...prev, [field]: value }));
    // Clear error when user starts typing
    if (formErrors[field]) {
      setFormErrors(prev => ({ ...prev, [field]: '' }));
    }
  };

  const handleTaskSubmit = async (e: React.FormEvent) => {
    e.preventDefault();
    
    if (!validateForm()) {
      return;
    }

    setIsSubmitting(true);
    
    try {
      // Simulate API call
      await new Promise(resolve => setTimeout(resolve, 1000));
      
      console.log('Creating task:', taskForm);
      
      // Reset form
      setTaskForm({
        name: '',
        assignee: '',
        dueDate: '',
        description: ''
      });
      setFormErrors({});
      
      // Call the onCreateTask callback
      onCreateTask();
      
    } catch (error) {
      console.error('Error creating task:', error);
    } finally {
      setIsSubmitting(false);
    }
  };

  const handleTaskCancel = () => {
    setTaskForm({
      name: '',
      assignee: '',
      dueDate: '',
      description: ''
    });
    setFormErrors({});
    setSelectedOption('main');
  };

  if (!shouldRender) return null;

  const handleWorkClick = () => {
    setSelectedOption('work');
  };

  const handleTaskClick = () => {
    setSelectedOption('task');
  };

  const handleBackClick = () => {
    setSelectedOption('main');
    setSearchQuery('');
  };

  const handleProcessSelect = (processId: string) => {
    console.log('Selected process:', processId);
    // Here you would typically navigate to the process or call a callback
    onCreateWork();
  };

  return (
    <div 
      className={`fixed inset-0 bg-black bg-opacity-50 backdrop-blur-sm flex items-center justify-center z-50 transition-all duration-300 ${
        isVisible ? 'opacity-100' : 'opacity-0'
      }`}
      onClick={onClose}
    >
      <div 
        className={`bg-white rounded-xl shadow-2xl max-w-2xl w-full mx-4 transform transition-all duration-300 ${
          isVisible ? 'scale-100 opacity-100 translate-y-0' : 'scale-95 opacity-0 translate-y-4'
        }`}
        onClick={(e) => e.stopPropagation()}
      >
        {/* Header */}
        <div className="flex items-center justify-between p-6 border-b border-gray-200">
          <div className="flex items-center gap-3">
            {(selectedOption === 'work' || selectedOption === 'task') && (
              <button
                onClick={handleBackClick}
                className="text-gray-400 hover:text-gray-600 transition-colors p-1 rounded-lg hover:bg-gray-100"
              >
                <ArrowLeft className="w-5 h-5" />
              </button>
            )}
            <h2 className="text-xl font-semibold text-gray-900">
              {selectedOption === 'task' ? 'Create task' : 'Create'}
            </h2>
          </div>
          
          {selectedOption === 'work' && (
            <div className="flex items-center gap-2">
              <div className="relative">
                <Search className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
                <input
                  type="text"
                  placeholder="Search processes..."
                  value={searchQuery}
                  onChange={(e) => setSearchQuery(e.target.value)}
                  className="pl-10 pr-4 py-2 border border-gray-200 rounded-lg text-sm focus:outline-none focus:ring-2 focus:ring-blue-500 focus:border-transparent"
                />
              </div>
            </div>
          )}
          
          <button
            onClick={onClose}
            className="text-gray-400 hover:text-gray-600 transition-colors p-1 rounded-lg hover:bg-gray-100"
          >
            <X className="w-5 h-5" />
          </button>
        </div>

        {/* Content */}
        <div className="p-6">
          {selectedOption === 'main' ? (
            <>
              <p className="text-gray-600 mb-6 text-center">Select an item below to create</p>
              
              <div className="grid grid-cols-2 gap-4">
                {/* Work Option */}
                <button
                  onClick={handleWorkClick}
                  className="bg-white border-2 border-gray-200 rounded-xl p-6 hover:border-blue-400 hover:shadow-lg hover:scale-105 transition-all duration-200 flex flex-col items-center text-center group"
                >
                  <div className="w-16 h-16 bg-gray-100 rounded-xl flex items-center justify-center mb-4 group-hover:bg-blue-50 transition-colors duration-200">
                    <Inbox className="w-8 h-8 text-gray-600 group-hover:text-blue-600 transition-colors duration-200" />
                  </div>
                  <span className="text-gray-700 font-medium text-lg">Work</span>
                </button>

                {/* Tasks Option */}
                <button
                  onClick={handleTaskClick}
                  className="bg-white border-2 border-gray-200 rounded-xl p-6 hover:border-green-400 hover:shadow-lg hover:scale-105 transition-all duration-200 flex flex-col items-center text-center group"
                >
                  <div className="w-16 h-16 bg-gray-100 rounded-xl flex items-center justify-center mb-4 group-hover:bg-green-50 transition-colors duration-200">
                    <CheckSquare className="w-8 h-8 text-gray-600 group-hover:text-green-600 transition-colors duration-200" />
                  </div>
                  <span className="text-gray-700 font-medium text-lg">Tasks</span>
                </button>
              </div>
            </>
          ) : selectedOption === 'work' ? (
            <>
              <p className="text-gray-600 mb-6 text-center">Select a process below to create</p>
              
              <div className="grid grid-cols-1 gap-3 max-h-96 overflow-y-auto">
                {deploymentLoading ? (
                  <div className="text-center py-8 text-gray-500">
                    <div className="animate-spin rounded-full h-12 w-12 border-b-2 border-blue-500 mx-auto mb-4"></div>
                    <p>Loading deployments...</p>
                  </div>
                ) : deploymentError ? (
                  <div className="text-center py-8 text-red-500">
                    <div className="w-12 h-12 mx-auto mb-4 text-red-300">
                      <X className="w-12 h-12" />
                    </div>
                    <p>Failed to load deployments</p>
                    <p className="text-sm text-gray-500 mt-2">{deploymentError.message}</p>
                    <button
                      onClick={() => listDeployments()}
                      className="mt-4 px-4 py-2 bg-blue-500 text-white rounded-lg hover:bg-blue-600 transition-colors"
                    >
                      Retry
                    </button>
                  </div>
                ) : filteredProcesses.length === 0 && !deploymentLoading ? (
                  <div className="text-center py-8 text-gray-500">
                    <Search className="w-12 h-12 mx-auto mb-4 text-gray-300" />
                    <p>
                      {searchQuery 
                        ? `No processes found matching "${searchQuery}"` 
                        : 'No deployments available'
                      }
                    </p>
                  </div>
                ) : (
                  filteredProcesses.map((process) => {
                    const IconComponent = process.icon;
                    return (
                      <button
                        key={process.id}
                        onClick={() => handleProcessSelect(process.id)}
                        className="bg-white border border-gray-200 rounded-xl p-4 hover:border-blue-400 hover:shadow-lg hover:scale-[1.02] transition-all duration-200 flex items-center gap-4 text-left group"
                      >
                        <div className="w-12 h-12 bg-gray-100 rounded-lg flex items-center justify-center group-hover:bg-blue-50 transition-colors duration-200">
                          <IconComponent className="w-6 h-6 text-gray-600 group-hover:text-blue-600 transition-colors duration-200" />
                        </div>
                        <div className="flex-1">
                          <h3 className="text-gray-900 font-medium text-lg group-hover:text-blue-600 transition-colors duration-200">
                            {process.name}
                          </h3>
                          <p className="text-gray-500 text-sm mt-1">
                            {process.description}
                          </p>
                        </div>
                      </button>
                    );
                  })
                )}
              </div>
            </>
          ) : selectedOption === 'task' ? (
            <form onSubmit={handleTaskSubmit} className="space-y-6">
              {/* Name Field */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Name <span className="text-red-500">*</span>
                </label>
                <input
                  type="text"
                  value={taskForm.name}
                  onChange={(e) => handleInputChange('name', e.target.value)}
                  className={`w-full px-3 py-2 border rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500 ${
                    formErrors.name ? 'border-red-500' : 'border-gray-300'
                  }`}
                  placeholder="Enter task name"
                />
                {formErrors.name && (
                  <p className="text-red-500 text-sm mt-1">{formErrors.name}</p>
                )}
              </div>

              {/* Assignee Field */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Assignee
                </label>
                <div className="relative">
                  <User className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
                  <select
                    value={taskForm.assignee}
                    onChange={(e) => handleInputChange('assignee', e.target.value)}
                    className="w-full pl-10 pr-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  >
                    <option value="">Select an assignee</option>
                    {users.map(user => (
                      <option key={user.id} value={user.id}>
                        {user.name}
                      </option>
                    ))}
                  </select>
                </div>
              </div>

              {/* Due Date Field */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Due date
                </label>
                <div className="relative">
                  <Calendar className="w-4 h-4 absolute left-3 top-1/2 transform -translate-y-1/2 text-gray-400" />
                  <input
                    type="date"
                    value={taskForm.dueDate}
                    onChange={(e) => handleInputChange('dueDate', e.target.value)}
                    className="w-full pl-10 pr-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  />
                </div>
              </div>

              {/* Description Field */}
              <div>
                <label className="block text-sm font-medium text-gray-700 mb-2">
                  Description
                </label>
                <textarea
                  value={taskForm.description}
                  onChange={(e) => handleInputChange('description', e.target.value)}
                  rows={4}
                  className="w-full px-3 py-2 border border-gray-300 rounded-lg focus:outline-none focus:ring-2 focus:ring-blue-500"
                  placeholder="Enter task description"
                />
              </div>

              {/* Footer Buttons */}
              <div className="flex justify-end gap-3 pt-4 border-t border-gray-200">
                <button
                  type="button"
                  onClick={handleTaskCancel}
                  className="px-4 py-2 text-gray-600 bg-gray-100 rounded-lg hover:bg-gray-200 transition-colors"
                >
                  Cancel
                </button>
                <button
                  type="submit"
                  disabled={isSubmitting}
                  className="px-4 py-2 bg-red-500 text-white rounded-lg hover:bg-red-600 disabled:opacity-50 disabled:cursor-not-allowed transition-colors flex items-center gap-2"
                >
                  {isSubmitting ? (
                    <>
                      <div className="animate-spin rounded-full h-4 w-4 border-b-2 border-white"></div>
                      Creating...
                    </>
                  ) : (
                    'Submit'
                  )}
                </button>
              </div>
            </form>
          ) : null}
        </div>
      </div>
    </div>
  );
};

export default CreateModal;
