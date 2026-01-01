// Model categories and types
export const MODEL_CATEGORIES = {
  DMN: 'dmn',
  BPMN: 'bpmn',
  CMMN: 'cmmn',
  DECISION: 'decision',
  DECISION_SERVICE: 'decisionservice',
  PROCESS: 'process',
  CASE: 'case',
} as const;

export const CATEGORY_LABELS: Record<string, string> = {
  [MODEL_CATEGORIES.DMN]: 'Decision Table (DMN)',
  [MODEL_CATEGORIES.BPMN]: 'Process (BPMN)',
  [MODEL_CATEGORIES.CMMN]: 'Case (CMMN)',
  [MODEL_CATEGORIES.DECISION_SERVICE]: 'Decision Service',
};

export const CATEGORY_ICONS: Record<string, string> = {
  [MODEL_CATEGORIES.DMN]: 'table',
  [MODEL_CATEGORIES.BPMN]: 'code',
  [MODEL_CATEGORIES.CMMN]: 'file-text',
  [MODEL_CATEGORIES.DECISION_SERVICE]: 'table',
};

export const CATEGORY_COLORS: Record<string, string> = {
  [MODEL_CATEGORIES.DMN]: '#722ed1',
  [MODEL_CATEGORIES.BPMN]: '#1890ff',
  [MODEL_CATEGORIES.CMMN]: '#52c41a',
  [MODEL_CATEGORIES.DECISION_SERVICE]: '#9254de',
};
