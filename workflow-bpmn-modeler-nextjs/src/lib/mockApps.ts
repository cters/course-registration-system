// Mock data for apps to test the functionality
import { App } from '@/types/app';

export const mockApps: App[] = [
  {
    id: '1',
    name: 'BPMN Process',
    key: 'bpmn-process',
    description: 'Business process management application',
    workspaceId: 'workspace-1',
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    createdBy: 'user-1',
    updatedBy: 'user-1',
    status: 'active',
    metadata: {}
  },
  {
    id: '2',
    name: 'Decision Engine',
    key: 'decision-engine',
    description: 'Decision table management system',
    workspaceId: 'workspace-1',
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    createdBy: 'user-1',
    updatedBy: 'user-1',
    status: 'active',
    metadata: {}
  },
  {
    id: '3',
    name: 'Form Builder',
    key: 'form-builder',
    description: 'Dynamic form creation and management',
    workspaceId: 'workspace-1',
    createdAt: new Date().toISOString(),
    updatedAt: new Date().toISOString(),
    createdBy: 'user-1',
    updatedBy: 'user-1',
    status: 'active',
    metadata: {}
  }
];

// Mock API functions for testing
export const mockAppApi = {
  getApps: async (workspaceId: string): Promise<App[]> => {
    // Simulate API delay
    await new Promise(resolve => setTimeout(resolve, 500));
    return mockApps.filter(app => app.workspaceId === workspaceId);
  },

  createApp: async (appData: any): Promise<App> => {
    await new Promise(resolve => setTimeout(resolve, 300));
    const newApp: App = {
      id: Date.now().toString(),
      ...appData,
      createdAt: new Date().toISOString(),
      updatedAt: new Date().toISOString(),
      createdBy: 'user-1',
      updatedBy: 'user-1',
      status: 'active',
      metadata: {}
    };
    mockApps.push(newApp);
    return newApp;
  },

  updateApp: async (id: string, updates: any): Promise<App> => {
    await new Promise(resolve => setTimeout(resolve, 300));
    const appIndex = mockApps.findIndex(app => app.id === id);
    if (appIndex === -1) throw new Error('App not found');
    
    mockApps[appIndex] = {
      ...mockApps[appIndex],
      ...updates,
      updatedAt: new Date().toISOString(),
      updatedBy: 'user-1'
    };
    return mockApps[appIndex];
  },

  deleteApp: async (id: string): Promise<boolean> => {
    await new Promise(resolve => setTimeout(resolve, 300));
    const appIndex = mockApps.findIndex(app => app.id === id);
    if (appIndex === -1) return false;
    
    mockApps.splice(appIndex, 1);
    return true;
  }
};
