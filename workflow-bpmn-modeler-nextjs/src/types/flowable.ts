// Flowable API Types based on Swagger specification

// Base response interfaces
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

export interface AppDefinitionActionRequest {
  category: string;
}

export type DataResponseAppDefinitionResponse = DataResponse<AppDefinitionResponse>;

// App Deployment types
export interface AppDeploymentResponse {
  id: string;
  name: string;
  deploymentTime: string;
  category: string;
  url: string;
  tenantId: string;
}

export interface AppDeploymentResourceResponse {
  id: string;
  url: string;
  contentUrl: string;
  mimeType: string;
}

export type DataResponseAppDeploymentResponse = DataResponse<AppDeploymentResponse>;

// App Variable types
export interface EngineRestVariable {
  name: string;
  type: string;
  value: string;
  valueUrl: string;
  scope: string;
}

export interface AppVariableResource {
  name: string;
  type: string;
  value: string;
}

export interface AppVariableCollectionResource {
  variables: AppVariableResource[];
}

export type DataResponseEngineRestVariable = DataResponse<EngineRestVariable>;

// Page Definition types
export interface PageDefinitionResponse {
  id: string;
  url: string;
  category: string;
  key: string;
  version: number;
  name: string;
  description: string;
  pageUrl: string;
  appDefinitionId: string;
  appDefinitionUrl: string;
  deploymentId: string;
  deploymentUrl: string;
  tenantId: string;
}

export type DataResponsePageDefinitionResponse = DataResponse<PageDefinitionResponse>;

// Query parameters interfaces
export interface AppDefinitionsQuery {
  category?: string;
  categoryLike?: string;
  categoryNotEquals?: string;
  key?: string;
  keyLike?: string;
  name?: string;
  nameLike?: string;
  resourceName?: string;
  resourceNameLike?: string;
  version?: string;
  versionGreaterThan?: string;
  versionGreaterThanOrEquals?: string;
  versionLowerThan?: string;
  versionLowerThanOrEquals?: string;
  onlyFlowApps?: boolean;
  type?: string;
  subType?: string;
  state?: string;
  subState?: string;
  appUrl?: string;
  deploymentId?: string;
  tenantId?: string;
  tenantIdLike?: string;
  withoutTenantId?: string;
  latest?: boolean;
  sort?: 'key' | 'category' | 'id' | 'version' | 'name' | 'deploymentId' | 'tenantId';
}

export interface AppDeploymentsQuery {
  name?: string;
  nameLike?: string;
  category?: string;
  categoryNotEquals?: string;
  creatorId?: string;
  tenantId?: string;
  tenantIdLike?: string;
  withoutTenantId?: boolean;
  sort?: 'id' | 'name' | 'deployTime' | 'tenantId';
}

export interface AppVariablesQuery {
  id?: string;
  appDefinitionKey?: string;
  variableName?: string;
  variableNameLike?: string;
  tenantId?: string;
  tenantIdLike?: string;
  withoutTenantId?: string;
  sort?: 'name';
}

export interface PageDefinitionsQuery {
  id?: string;
  appDefinitionId?: string;
  appDefinitionKey?: string;
  key?: string;
  keyLike?: string;
  name?: string;
  nameLike?: string;
  pageUrl?: string;
  deploymentId?: string;
  tenantId?: string;
  tenantIdLike?: string;
  withoutTenantId?: string;
  sort?: 'key' | 'category' | 'id' | 'version' | 'name' | 'deploymentId' | 'tenantId';
}

// Deployment types
export interface DeploymentResponse {
  id: string;
  name: string;
  deploymentTime: string;
  category: string;
  url: string;
  tenantId: string;
}

export interface DeploymentCreateRequest {
  file: File;
  deploymentKey?: string;
  deploymentName?: string;
  tenantId?: string;
}

export interface DeploymentQuery {
  name?: string;
  nameLike?: string;
  category?: string;
  categoryNotEquals?: string;
  parentDeploymentId?: string;
  parentDeploymentIdLike?: string;
  tenantId?: string;
  tenantIdLike?: string;
  withoutTenantId?: boolean;
  sort?: 'id' | 'name' | 'deployTime' | 'tenantId';
}

export type DataResponseDeploymentResponse = DataResponse<DeploymentResponse>;
