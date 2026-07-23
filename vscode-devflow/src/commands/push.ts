import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

export async function pushCommand(): Promise<void> {
  // Preguntar si quiere especificar rama destino
  const targetOptions = [
    { label: 'Usar default (develop)', value: undefined },
    { label: 'Especificar rama destino...', value: 'custom' }
  ];

  const targetChoice = await vscode.window.showQuickPick(targetOptions, {
    placeHolder: 'Selecciona la rama destino para la MR'
  });

  if (!targetChoice) return;

  let target: string | undefined;
  if (targetChoice.value === 'custom') {
    target = await vscode.window.showInputBox({
      prompt: 'Rama destino',
      placeHolder: 'develop, main, feature/otra-rama...'
    });
    if (!target) return;
  }

  // Pedir descripción opcional
  const description = await vscode.window.showInputBox({
    prompt: 'Descripción de la MR (opcional)',
    placeHolder: 'Descripción breve de los cambios...'
  });

  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'Creando MR...',
      cancellable: false
    },
    async () => {
      const result = await devflow.push(target, description);

      if (result.success) {
        // Extraer URL de la MR del output
        const urlMatch = result.stdout.match(/https?:\/\/[^\s]+merge_requests\/\d+/);
        if (urlMatch) {
          const openMR = await vscode.window.showInformationMessage(
            'MR creada exitosamente',
            'Abrir en navegador'
          );
          if (openMR) {
            vscode.env.openExternal(vscode.Uri.parse(urlMatch[0]));
          }
        } else {
          vscode.window.showInformationMessage(result.stdout || 'Push completado');
        }
        // Refrescar views
        vscode.commands.executeCommand('devflow.refreshMRs');
        vscode.commands.executeCommand('devflow.refreshStack');
      } else {
        vscode.window.showErrorMessage(`Error: ${result.stderr}`);
      }
    }
  );
}

export async function mrReadyCommand(): Promise<void> {
  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'Marcando MR como Ready...',
      cancellable: false
    },
    async () => {
      const result = await devflow.mrReady();

      if (result.success) {
        vscode.window.showInformationMessage('MR marcada como Ready');
        vscode.commands.executeCommand('devflow.refreshMRs');
      } else {
        vscode.window.showErrorMessage(`Error: ${result.stderr}`);
      }
    }
  );
}
