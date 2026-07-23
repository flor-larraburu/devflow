import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

export async function statusCommand(): Promise<void> {
  const result = await devflow.status();

  if (result.success) {
    vscode.window.showInformationMessage(result.stdout.trim() || 'Sin sesión activa');
  } else {
    vscode.window.showWarningMessage(result.stderr || 'No hay tracking activo');
  }
}

export async function stopCommand(): Promise<void> {
  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'Pausando timer...',
      cancellable: false
    },
    async () => {
      const result = await devflow.stop();

      if (result.success) {
        vscode.window.showInformationMessage(result.stdout.trim() || 'Timer pausado');
        vscode.commands.executeCommand('devflow.refreshStatusBar');
      } else {
        vscode.window.showErrorMessage(`Error: ${result.stderr}`);
      }
    }
  );
}

export async function restartCommand(): Promise<void> {
  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'Reanudando timer...',
      cancellable: false
    },
    async () => {
      const result = await devflow.restart();

      if (result.success) {
        vscode.window.showInformationMessage(result.stdout.trim() || 'Timer reanudado');
        vscode.commands.executeCommand('devflow.refreshStatusBar');
      } else {
        vscode.window.showErrorMessage(`Error: ${result.stderr}`);
      }
    }
  );
}
