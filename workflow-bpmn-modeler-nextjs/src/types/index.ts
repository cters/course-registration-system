// TypeScript interfaces for the BPMN modeler

export interface User {
  name: string;
  id: string;
}

export interface Group {
  name: string;
  id: string;
}

export interface Category {
  name: string;
  id: string;
}

export interface ProcessData {
  id: string;
  name: string;
  category: string;
}

export interface SaveResult {
  process: ProcessData;
  xml: string;
  svg: string;
}

export interface BpmnModelerProps {
  xml?: string;
  users?: User[];
  groups?: Group[];
  categorys?: Category[];
  isView?: boolean;
  onSave?: (data: SaveResult) => void;
}

// BPMN Modeler interface
export interface BpmnModelerInstance {
  get: (key: string) => unknown;
  importXML: (xml: string) => Promise<unknown>;
  saveXML: (options?: { format?: boolean }) => Promise<{ xml: string }>;
  saveSVG: (options?: { format?: boolean }) => Promise<{ svg: string }>;
  getDefinitions: () => { rootElements: unknown[] };
  destroy: () => void;
  on: (event: string, handler: (e: unknown) => void) => void;
  off: (event: string, handler: (e: unknown) => void) => void;
}

export interface PanelProps {
  modeler: BpmnModelerInstance;
  users: User[];
  groups: Group[];
  categorys: Category[];
}

export interface WorkflowBpmnModelerProps extends BpmnModelerProps {
  className?: string;
  workspaceId?: string;
  appId?: string;
  modelId?: string;
  modelName?: string;
  modelData?: any; // New prop for model metadata
}

// Message event data for iframe communication
export interface MessageEventData {
  xml?: string;
  users?: User[];
  groups?: Group[];
  categorys?: Category[];
  isView?: boolean;
}

// Re-export workspace types
export * from './workspace';

// Re-export model types
export * from './model';

// Re-export Flowable API types
export * from './flowable';
