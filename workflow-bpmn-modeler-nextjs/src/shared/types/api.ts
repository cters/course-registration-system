// API types from Flowable
export interface DataResponse<T> {
  data: T[];
  total: number;
  start: number;
  size: number;
  order: string;
  sort: string;
}

// App Definition types
export interface AppDefinitionResponse {
  id: string;
  url: string;
  category: string;
  key: string;
  description: string;
  name: string;
  version: number;
  resourceName: string;
  deploymentId: string;
  deploymentUrl: string;
  graphicalNotationDefined: boolean;
  suspendState: boolean;
  suspendStateName: string;
  tenantId: string;
}

// App Deployment types
export interface AppDeploymentResponse {
  id: string;
  name: string;
  deploymentTime: string;
  category: string;
  url: string;
  tenantId: string;
}

// Model types
export interface ModelResponse {
  id: string;
  name: string;
  key: string;
  category: string;
  version: number;
  deploymentId?: string;
  lastUpdateTime?: string;
  createdBy?: string;
  tenantId?: string;
  metaInfo?: string;
  description?: string;
}

export interface ModelCreateRequest {
  name: string;
  key: string;
  category?: string;
  metaInfo?: string;
  tenantId?: string;
}

export interface ModelUpdateRequest extends Partial<ModelCreateRequest> {
  version?: number;
}
