// Model API Types based on the provided API specification

export interface ModelResponse {
  id: string;
  name?: string;
  key?: string;
  category?: string;
  version?: number;
  metaInfo?: string;
  deploymentId?: string;
  tenantId?: string;
  url?: string;
  createTime?: string;
  lastUpdateTime?: string;
  deploymentUrl?: string;
  sourceUrl?: string;
  sourceExtraUrl?: string;
}

export interface ModelRequest {
  name?: string;
  key?: string;
  category?: string;
  version?: number;
  metaInfo?: string;
  deploymentId?: string;
  tenantId?: string;
}

export interface DataResponseModelResponse {
  data: ModelResponse[];
  total: number;
  start: number;
  sort?: string;
  order?: string;
  size: number;
}

export interface QueryModelsParams {
  id?: string;
  category?: string;
  categoryLike?: string;
  categoryNotEquals?: string;
  name?: string;
  nameLike?: string;
  key?: string;
  deploymentId?: string;
  version?: number;
  latestVersion?: boolean;
  deployed?: boolean;
  tenantId?: string;
  tenantIdLike?: string;
  withoutTenantId?: boolean;
  sort?: 'id' | 'category' | 'createTime' | 'key' | 'lastUpdateTime' | 'name' | 'version' | 'tenantId';
}

export interface ModelError {
  message: string;
  status?: number;
  code?: string;
}

export interface ModelSourceResponse {
  data: string;
  contentType: string;
}
