import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

interface StackEntry {
  branch: string;
  parent?: string;
  mrUrl?: string;
  children: StackEntry[];
}

export class StackTreeProvider implements vscode.TreeDataProvider<StackEntry> {
  private _onDidChangeTreeData = new vscode.EventEmitter<StackEntry | undefined>();
  readonly onDidChangeTreeData = this._onDidChangeTreeData.event;

  private stackData: StackEntry[] = [];

  refresh(): void {
    this.loadStack();
    this._onDidChangeTreeData.fire(undefined);
  }

  private async loadStack(): Promise<void> {
    const result = await devflow.stackList();

    if (result.success && result.stdout) {
      this.stackData = this.parseStackOutput(result.stdout);
    } else {
      this.stackData = [];
    }
  }

  private parseStackOutput(output: string): StackEntry[] {
    // Parsear el output de devflow stack list
    // Formato esperado: líneas con indentación mostrando jerarquía
    const entries: StackEntry[] = [];
    const lines = output.split('\n').filter(l => l.trim());

    for (const line of lines) {
      const branchMatch = line.match(/([^\s→]+)/);
      if (branchMatch) {
        entries.push({
          branch: branchMatch[1],
          children: []
        });
      }
    }

    return entries;
  }

  getTreeItem(element: StackEntry): vscode.TreeItem {
    const item = new vscode.TreeItem(
      element.branch,
      element.children.length > 0
        ? vscode.TreeItemCollapsibleState.Expanded
        : vscode.TreeItemCollapsibleState.None
    );

    item.iconPath = new vscode.ThemeIcon('git-branch');
    item.contextValue = 'stack-branch';

    if (element.mrUrl) {
      item.description = 'MR abierta';
      item.tooltip = element.mrUrl;
    }

    return item;
  }

  async getChildren(element?: StackEntry): Promise<StackEntry[]> {
    if (!element) {
      await this.loadStack();
      return this.stackData;
    }
    return element.children;
  }
}
