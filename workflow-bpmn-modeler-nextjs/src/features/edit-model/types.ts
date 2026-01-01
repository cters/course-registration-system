// Edit model feature types
import { ModelUpdatePayload } from '@/entities/model';

export interface EditModelFormValues extends Partial<ModelUpdatePayload> {}

export interface EditModelState {
  loading: boolean;
  error?: string;
  success: boolean;
}
