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

export interface BpmnModelerInstance {
  importXML(xml: string): Promise<void>;
  saveXML(options?: { format?: boolean }): Promise<{ xml: string }>;
  saveSVG(options?: { format?: boolean }): Promise<{ svg: string }>;
  getDefinitions(): any;
  get(name: string): any;
  destroy(): void;
  [key: string]: any;
}

export interface BpmnModelerProps {
  xml?: string;
  users?: any[];
  groups?: any[];
  categorys?: any[];
  isView?: boolean;
  onSave?: (result: SaveResult) => void;
}
