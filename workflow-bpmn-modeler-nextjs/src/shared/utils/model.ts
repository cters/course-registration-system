// Utility functions for model operations
import { MODEL_CATEGORIES } from '../constants';

export function categorizeModel(name: string, key: string, category: string): string {
  const lowerName = name.toLowerCase();
  const lowerKey = key.toLowerCase();
  const lowerCategory = category.toLowerCase();

  if (
    lowerName.includes('decisionservice') ||
    lowerKey.includes('decisionservice') ||
    lowerCategory.includes('decisionservice')
  ) {
    return MODEL_CATEGORIES.DECISION_SERVICE;
  }

  if (
    lowerName.includes('dmn') ||
    lowerKey.includes('dmn') ||
    lowerCategory.includes('decision') ||
    lowerCategory.includes('dmn')
  ) {
    return MODEL_CATEGORIES.DMN;
  }

  if (
    lowerName.includes('case') ||
    lowerKey.includes('case') ||
    lowerCategory.includes('case') ||
    lowerCategory.includes('cmmn')
  ) {
    return MODEL_CATEGORIES.CMMN;
  }

  // Default to BPMN for all other models
  return MODEL_CATEGORIES.BPMN;
}

export function getModelEditorPath(modelCategory: string, modelId: string, modelName: string): string {
  const encodedName = encodeURIComponent(modelName);
  const params = `?modelId=${modelId}&modelName=${encodedName}`;

  switch (modelCategory) {
    case MODEL_CATEGORIES.DECISION_SERVICE:
      return `/decision-service${params}`;
    case MODEL_CATEGORIES.DMN:
      return `/dmn${params}`;
    case MODEL_CATEGORIES.CMMN:
      return `/case${params}`;
    case MODEL_CATEGORIES.BPMN:
    default:
      return `/bpmn${params}`;
  }
}

export function getFileExtension(category: string): string {
  switch (category.toLowerCase()) {
    case MODEL_CATEGORIES.DMN:
    case MODEL_CATEGORIES.DECISION:
      return 'dmn';
    case MODEL_CATEGORIES.BPMN:
    case MODEL_CATEGORIES.PROCESS:
      return 'bpmn';
    case MODEL_CATEGORIES.CMMN:
    case MODEL_CATEGORIES.CASE:
      return 'cmmn';
    default:
      return 'xml';
  }
}
