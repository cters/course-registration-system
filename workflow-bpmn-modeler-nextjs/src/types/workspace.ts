// Workspace API Types based on the provided API specification

export interface WorkspaceResponse {
  id: string;
  key: string;
  tenantId: string;
  name?: string;
  description?: string;
  visibility?: 'public' | 'private';
  allowedPackageType?: 'app' | 'plugin';
  sharedWorkspace?: SharedWorkspace;
  createdAt: string;
  createdBy?: string;
  updatedAt?: string;
  updatedBy?: string;
  state?: ('readonly')[];
  permissions?: string[];
}

export interface SharedWorkspace {
  // Define based on your actual SharedWorkspace structure
  [key: string]: any;
}

export interface WorkspaceCreateRequest {
  key: string;
  name?: string;
  description?: string;
  allowedPackageType?: 'app' | 'plugin';
  visibility?: 'public' | 'private';
  tenantId?: string;
}

export interface DataResponseWorkspaceResponse {
  data: WorkspaceResponse[];
  total: number;
  start: number;
  sort?: string;
  order?: string;
  size: number;
}

export interface QueryWorkspacesParams {
  allowedPackageType?: 'app' | 'plugin';
  keyNotIn?: any[];
  searchText?: string;
  tenantId?: string;
}

export interface WorkspaceError {
  message: string;
  status?: number;
  code?: string;
}
