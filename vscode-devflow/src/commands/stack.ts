import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

export async function stackNewCommand(): Promise<void> {
  // Pedir nombre de la rama
  const branchName = await vscode.window.showInputBox({
    prompt: 'Nombre de la nueva rama (ej: feature/PEOIT-123-nueva-funcionalidad)',
    placeHolder: 'feature/JIRA-123-descripcion',
    validateInput: (value) => {
      if (!value || value.trim() === '') {
        return 'El nombre de la rama es requerido';
      }
      if (value.includes(' ')) {
        return 'El nombre de la rama no puede contener espacios';
      }
      return null;
    }
  });

  if (!branchName) {
    return; // Usuario canceló
  }

  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: `Creando rama ${branchName}...`,
      cancellable: false
    },
    async () => {
      const result = await devflow.stackNew(branchName);

      if (result.success) {
        vscode.window.showInformationMessage(
          `Rama ${branchName} creada y registrada en el stack`
        );
        // Refrescar el tree view del stack
        vscode.commands.executeCommand('devflow.refreshStack');
      } else {
        vscode.window.showErrorMessage(
          `Error al crear rama: ${result.stderr}`
        );
      }
    }
  );
}

export async function stackListCommand(): Promise<void> {
  const result = await devflow.stackList();

  if (result.success) {
    // Mostrar en output channel
    const outputChannel = vscode.window.createOutputChannel('DevFlow Stack');
    outputChannel.clear();
    outputChannel.appendLine('=== Branch Stack ===\n');
    outputChannel.appendLine(result.stdout || 'No hay ramas en el stack');
    outputChannel.show();
  } else {
    vscode.window.showErrorMessage(`Error: ${result.stderr}`);
  }
}
