import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

interface MREntry {
  iid: string;
  title: string;
  url: string;
  isDraft: boolean;
  sourceBranch: string;
  targetBranch: string;
}

export class MRsTreeProvider implements vscode.TreeDataProvider<MREntry> {
  private _onDidChangeTreeData = new vscode.EventEmitter<MREntry | undefined>();
  readonly onDidChangeTreeData = this._onDidChangeTreeData.event;

  private mrsData: MREntry[] = [];

  refresh(): void {
    this.loadMRs();
    this._onDidChangeTreeData.fire(undefined);
  }

  private async loadMRs(): Promise<void> {
    const result = await devflow.mrs();

    if (result.success && result.stdout) {
      this.mrsData = this.parseMRsOutput(result.stdout);
    } else {
      this.mrsData = [];
    }
  }

  private parseMRsOutput(output: string): MREntry[] {
    const entries: MREntry[] = [];
    const lines = output.split('\n').filter(l => l.trim());

    for (const line of lines) {
      // Parsear líneas tipo: "!123 | Draft: Mi título | feature/rama → develop"
      const iidMatch = line.match(/!(\d+)/);
      const titleMatch = line.match(/\|\s*(.+?)\s*\|/);
      const branchMatch = line.match(/(\S+)\s*→\s*(\S+)/);
      const isDraft = line.toLowerCase().includes('draft');

      if (iidMatch) {
        entries.push({
          iid: iidMatch[1],
          title: titleMatch ? titleMatch[1].replace(/^Draft:\s*/i, '') : `MR !${iidMatch[1]}`,
          url: '', // Se podría extraer de config
          isDraft,
          sourceBranch: branchMatch ? branchMatch[1] : '',
          targetBranch: branchMatch ? branchMatch[2] : ''
        });
      }
    }

    return entries;
  }

  getTreeItem(element: MREntry): vscode.TreeItem {
    const item = new vscode.TreeItem(
      `!${element.iid} ${element.title}`,
      vscode.TreeItemCollapsibleState.None
    );

    item.iconPath = new vscode.ThemeIcon(
      element.isDraft ? 'git-pull-request-draft' : 'git-pull-request'
    );

    item.description = `${element.sourceBranch} → ${element.targetBranch}`;
    item.contextValue = element.isDraft ? 'mr-draft' : 'mr-ready';

    item.command = {
      command: 'vscode.open',
      title: 'Abrir MR',
      arguments: [vscode.Uri.parse(element.url)]
    };

    return item;
  }

  async getChildren(element?: MREntry): Promise<MREntry[]> {
    if (!element) {
      await this.loadMRs();
      return this.mrsData;
    }
    return [];
  }
}
