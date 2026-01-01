// Create model feature types
import { ModelCreatePayload } from '@/entities/model';

export interface CreateModelFormValues {
  name: string;
  key: string;
  category: string;
  metaInfo?: string;
  tenantId?: string;
}

export interface CreateModelState {
  loading: boolean;
  error?: string;
  success: boolean;
  modelId?: string;
}
