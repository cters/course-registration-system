/**
 * Command Pattern for Editor Actions
 * Used for implementing Undo/Redo functionality
 */

export interface ICommand {
  execute(): void;
  undo(): void;
  redo(): void;
  getDescription(): string;
}

/**
 * CommandHistory manages undo/redo stacks
 */
export class CommandHistory {
  private undoStack: ICommand[] = [];
  private redoStack: ICommand[] = [];
  private maxStackSize = 100;
  private onChangeCallback?: () => void;

  /**
   * Execute a command and add to undo stack
   */
  executeCommand(command: ICommand): void {
    command.execute();
    this.undoStack.push(command);

    // Clear redo stack when new command is executed
    this.redoStack = [];

    // Maintain max stack size
    if (this.undoStack.length > this.maxStackSize) {
      this.undoStack.shift();
    }

    this.notifyChange();
  }

  /**
   * Undo the last command
   */
  undo(): void {
    if (!this.canUndo()) return;

    const command = this.undoStack.pop()!;
    command.undo();
    this.redoStack.push(command);
    this.notifyChange();
  }

  /**
   * Redo the last undone command
   */
  redo(): void {
    if (!this.canRedo()) return;

    const command = this.redoStack.pop()!;
    command.execute();
    this.undoStack.push(command);
    this.notifyChange();
  }

  /**
   * Check if undo is available
   */
  canUndo(): boolean {
    return this.undoStack.length > 0;
  }

  /**
   * Check if redo is available
   */
  canRedo(): boolean {
    return this.redoStack.length > 0;
  }

  /**
   * Get undo/redo state
   */
  getState(): { canUndo: boolean; canRedo: boolean } {
    return {
      canUndo: this.canUndo(),
      canRedo: this.canRedo(),
    };
  }

  /**
   * Clear history
   */
  clear(): void {
    this.undoStack = [];
    this.redoStack = [];
    this.notifyChange();
  }

  /**
   * Set callback for when history changes
   */
  setOnChangeCallback(callback: () => void): void {
    this.onChangeCallback = callback;
  }

  private notifyChange(): void {
    if (this.onChangeCallback) {
      this.onChangeCallback();
    }
  }

  /**
   * Get undo stack for debugging
   */
  getUndoStack(): string[] {
    return this.undoStack.map((cmd) => cmd.getDescription());
  }

  /**
   * Get redo stack for debugging
   */
  getRedoStack(): string[] {
    return this.redoStack.map((cmd) => cmd.getDescription());
  }
}

/**
 * Base command class for implementing specific commands
 */
export abstract class BaseCommand implements ICommand {
  protected description: string;

  constructor(description: string = "Command") {
    this.description = description;
  }

  abstract execute(): void;

  abstract undo(): void;

  redo(): void {
    this.execute();
  }

  getDescription(): string {
    return this.description;
  }
}

/**
 * Common command implementations
 */

// Command for changing node properties
export class ChangePropertyCommand extends BaseCommand {
  constructor(
    private target: any,
    private propertyName: string,
    private newValue: any,
    private oldValue: any
  ) {
    super(`Change ${propertyName}`);
  }

  execute(): void {
    this.target[this.propertyName] = this.newValue;
  }

  undo(): void {
    this.target[this.propertyName] = this.oldValue;
  }
}

// Command for adding a node
export class AddNodeCommand extends BaseCommand {
  constructor(
    private nodes: any[],
    private node: any
  ) {
    super(`Add ${node.type || "Node"}`);
  }

  execute(): void {
    this.nodes.push(this.node);
  }

  undo(): void {
    const index = this.nodes.indexOf(this.node);
    if (index > -1) {
      this.nodes.splice(index, 1);
    }
  }
}

// Command for deleting a node
export class DeleteNodeCommand extends BaseCommand {
  private nodeIndex: number = -1;

  constructor(
    private nodes: any[],
    private node: any
  ) {
    super(`Delete ${node.type || "Node"}`);
    this.nodeIndex = this.nodes.indexOf(node);
  }

  execute(): void {
    const index = this.nodes.indexOf(this.node);
    if (index > -1) {
      this.nodeIndex = index;
      this.nodes.splice(index, 1);
    }
  }

  undo(): void {
    if (this.nodeIndex >= 0) {
      this.nodes.splice(this.nodeIndex, 0, this.node);
    }
  }
}

// Command for adding a connection
export class AddConnectionCommand extends BaseCommand {
  constructor(
    private connections: any[],
    private connection: any
  ) {
    super(`Add Connection`);
  }

  execute(): void {
    this.connections.push(this.connection);
  }

  undo(): void {
    const index = this.connections.indexOf(this.connection);
    if (index > -1) {
      this.connections.splice(index, 1);
    }
  }
}

// Command for deleting a connection
export class DeleteConnectionCommand extends BaseCommand {
  private connectionIndex: number = -1;

  constructor(
    private connections: any[],
    private connection: any
  ) {
    super(`Delete Connection`);
    this.connectionIndex = this.connections.indexOf(connection);
  }

  execute(): void {
    const index = this.connections.indexOf(this.connection);
    if (index > -1) {
      this.connectionIndex = index;
      this.connections.splice(index, 1);
    }
  }

  undo(): void {
    if (this.connectionIndex >= 0) {
      this.connections.splice(this.connectionIndex, 0, this.connection);
    }
  }
}

// Command for moving a node
export class MoveNodeCommand extends BaseCommand {
  constructor(
    private node: any,
    private newPosition: { x: number; y: number },
    private oldPosition: { x: number; y: number }
  ) {
    super(`Move ${node.type || "Node"}`);
  }

  execute(): void {
    this.node.position = { ...this.newPosition };
  }

  undo(): void {
    this.node.position = { ...this.oldPosition };
  }
}
