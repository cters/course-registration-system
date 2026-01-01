// Decision Service entity types
export interface DecisionService {
  id: string;
  name: string;
  key: string;
  category: string;
  version: number;
  deploymentId?: string;
  lastUpdateTime?: string;
  createdBy?: string;
  tenantId?: string;
  description?: string;
}

export interface DecisionServiceCreatePayload {
  name: string;
  key: string;
  category?: string;
  description?: string;
  tenantId?: string;
}

export interface DecisionServiceUpdatePayload extends Partial<DecisionServiceCreatePayload> {
  version?: number;
}

export interface DecisionServiceDeployPayload {
  deploymentName: string;
  deploymentKey: string;
  description?: string;
  tenantId?: string;
  source: string; // DMN XML content
}

export interface DecisionServiceDeployResult {
  success: boolean;
  message?: string;
  error?: string;
  deploymentId?: string;
  timestamp?: string;
}
