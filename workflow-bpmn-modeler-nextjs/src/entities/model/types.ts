// Model entity types and interfaces
export interface Model {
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

export interface ModelCreatePayload {
  name: string;
  key: string;
  category: string;
  metaInfo?: string;
  tenantId?: string;
}

export interface ModelUpdatePayload extends Partial<ModelCreatePayload> {
  version?: number;
}

export interface ModelSourcePayload {
  modelId: string;
  source: string;
}

export interface ModelSource {
  data: string;
  contentType: string;
}
