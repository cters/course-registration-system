// Deployment entity types
export interface Deployment {
  id: string;
  name: string;
  deploymentTime: string;
  category: string;
  url: string;
  tenantId: string;
}

export interface DeploymentCreatePayload {
  file: File;
  deploymentKey?: string;
  deploymentName?: string;
  tenantId?: string;
}

export interface DeploymentResponse {
  id: string;
  name: string;
  deploymentTime: string;
  category?: string;
  url?: string;
  tenantId?: string;
}

export interface DeploymentResource {
  id: string;
  url: string;
  contentUrl: string;
  mimeType: string;
}
