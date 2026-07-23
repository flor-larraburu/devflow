import * as vscode from 'vscode';
import * as devflow from '../utils/devflow';

export async function jiraCreateCommand(): Promise<void> {
  const title = await vscode.window.showInputBox({
    prompt: 'Título del issue de Jira',
    placeHolder: 'Implementar nueva funcionalidad...',
    validateInput: (value) => {
      if (!value || value.trim() === '') {
        return 'El título es requerido';
      }
      return null;
    }
  });

  if (!title) return;

  await vscode.window.withProgress(
    {
      location: vscode.ProgressLocation.Notification,
      title: 'Creando issue en Jira...',
      cancellable: false
    },
    async () => {
      const result = await devflow.jiraCreate(title);

      if (result.success) {
        // Extraer Jira key y URL del output
        const keyMatch = result.stdout.match(/([A-Z]+-\d+)/);
        const urlMatch = result.stdout.match(/https?:\/\/[^\s]+browse\/[A-Z]+-\d+/);

        let message = 'Issue creado';
        if (keyMatch) {
          message = `Issue ${keyMatch[1]} creado`;
        }

        if (urlMatch) {
          const action = await vscode.window.showInformationMessage(
            message,
            'Abrir en Jira'
          );
          if (action) {
            vscode.env.openExternal(vscode.Uri.parse(urlMatch[0]));
          }
        } else {
          vscode.window.showInformationMessage(message);
        }

        // Refrescar stack (se creó una rama nueva)
        vscode.commands.executeCommand('devflow.refreshStack');
      } else {
        vscode.window.showErrorMessage(`Error: ${result.stderr}`);
      }
    }
  );
}
