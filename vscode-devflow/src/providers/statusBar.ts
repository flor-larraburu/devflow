import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

export class StatusBarProvider {
  private statusBarItem: vscode.StatusBarItem;
  private updateInterval: NodeJS.Timeout | undefined;

  constructor() {
    this.statusBarItem = vscode.window.createStatusBarItem(
      vscode.StatusBarAlignment.Left,
      100
    );
    this.statusBarItem.command = 'devflow.status';
    this.statusBarItem.tooltip = 'Click para ver estado de DevFlow';
  }

  async activate(): Promise<void> {
    const config = vscode.workspace.getConfiguration('devflow');
    if (!config.get<boolean>('showStatusBar', true)) {
      return;
    }

    await this.update();
    this.statusBarItem.show();

    // Actualizar cada 30 segundos
    this.updateInterval = setInterval(() => this.update(), 30000);
  }

  async update(): Promise<void> {
    try {
      const result = await devflow.status();

      if (result.success && result.stdout) {
        // Parsear output: "PEOIT-123 | 1h 23m | activo"
        const output = result.stdout.trim();

        // Extraer Jira key
        const jiraMatch = output.match(/([A-Z]+-\d+)/);
        // Extraer tiempo
        const timeMatch = output.match(/(\d+h\s*\d+m|\d+m|\d+h)/i);
        // Detectar si está pausado
        const isPaused = output.toLowerCase().includes('pausad');

        if (jiraMatch) {
          const jiraKey = jiraMatch[1];
          const time = timeMatch ? timeMatch[1] : '';
          const icon = isPaused ? '$(debug-pause)' : '$(clock)';

          this.statusBarItem.text = `${icon} ${jiraKey} ${time}`.trim();
          this.statusBarItem.backgroundColor = isPaused
            ? new vscode.ThemeColor('statusBarItem.warningBackground')
            : undefined;
        } else {
          this.statusBarItem.text = '$(clock) DevFlow';
          this.statusBarItem.backgroundColor = undefined;
        }
      } else {
        this.statusBarItem.text = '$(clock) DevFlow';
        this.statusBarItem.backgroundColor = undefined;
      }
    } catch {
      this.statusBarItem.text = '$(clock) DevFlow';
    }
  }

  refresh(): void {
    this.update();
  }

  dispose(): void {
    if (this.updateInterval) {
      clearInterval(this.updateInterval);
    }
    this.statusBarItem.dispose();
  }
}
