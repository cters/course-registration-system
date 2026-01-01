// Common error response type
export interface ApiError {
  message: string;
  status?: number;
  code?: string;
  details?: Record<string, any>;
}

// Common response wrapper
export interface ApiResponse<T> {
  data: T;
  error?: ApiError;
  success: boolean;
}

// Pagination types
export interface PaginationParams {
  page?: number;
  size?: number;
  sort?: string;
}

export interface PaginatedResponse<T> {
  data: T[];
  total: number;
  page?: number;
  size?: number;
}

// BPMN Panel types
export interface PanelProps {
  modeler: any;
  users?: any[];
  groups?: any[];
  categorys?: any[];
}

// Model types
export interface ModelRequest {
  key: string;
  name: string;
  category?: string;
  description?: string;
  metaInfo?: string;
  tenantId?: string;
}

export interface QueryModelsParams extends PaginationParams {
  key?: string;
  name?: string;
  category?: string;
  deployed?: boolean;
  tenantId?: string;
}
