// App entity types
export interface App {
  id: string;
  name: string;
  key: string;
  description?: string;
  version: number;
  deploymentId?: string;
  createdBy?: string;
  tenantId?: string;
  lastUpdateTime?: string;
}

export interface AppCreatePayload {
  name: string;
  key: string;
  category?: string;
  description?: string;
  tenantId?: string;
}

export interface AppUpdatePayload extends Partial<AppCreatePayload> {
  version?: number;
}
