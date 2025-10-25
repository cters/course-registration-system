// App API Types for the workflow BPMN modeler

export interface App {
  id: string;
  name: string;
  key: string;
  description?: string;
  workspaceId: string;
  createdAt: string;
  updatedAt: string;
  createdBy?: string;
  updatedBy?: string;
  status?: 'active' | 'inactive' | 'archived';
  metadata?: Record<string, any>;
}

export interface AppCreateRequest {
  name: string;
  key: string;
  description?: string;
  workspaceId: string;
  metadata?: Record<string, any>;
}

export interface AppUpdateRequest {
  name?: string;
  key?: string;
  description?: string;
  metadata?: Record<string, any>;
}

export interface QueryAppsParams {
  workspaceId?: string;
  searchText?: string;
  status?: string;
  page?: number;
  size?: number;
  sortBy?: string;
  sortOrder?: 'asc' | 'desc';
}

export interface AppsResponse {
  content: App[];
  totalElements: number;
  totalPages: number;
  size: number;
  number: number;
  first: boolean;
  last: boolean;
}
