// Deploy model feature types
import { DecisionServiceDeployPayload } from '@/entities/decision-service';

export interface DeployModelState {
  loading: boolean;
  error?: string;
  success: boolean;
  deploymentId?: string;
}

export type DeployPayload = DecisionServiceDeployPayload;
