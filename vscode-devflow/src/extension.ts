import * as vscode from 'vscode';

// Commands
import { pushCommand, mrReadyCommand } from './commands/push';
import { stackNewCommand, stackListCommand } from './commands/stack';
import { jiraCreateCommand } from './commands/jira';
import { statusCommand, stopCommand, restartCommand } from './commands/tracker';
import * as devflow from './utils/devflow';

// Providers
import { StatusBarProvider } from './providers/statusBar';
import { StackTreeProvider } from './providers/stackTree';
import { MRsTreeProvider } from './providers/mrsTree';

let statusBarProvider: StatusBarProvider;

export async function activate(context: vscode.ExtensionContext): Promise<void> {
  console.log('DevFlow extension activating...');

  // Verificar que devflow CLI está disponible
  const checkResult = await devflow.runDevflow(['--version']);
  if (!checkResult.success) {
    vscode.window.showWarningMessage(
      'DevFlow CLI no encontrado. Instálalo con: go install github.com/flor-larraburu/devflow/cmd/devflow@latest',
      'Ver instrucciones'
    ).then(action => {
      if (action) {
        vscode.env.openExternal(
          vscode.Uri.parse('https://github.com/flor-larraburu/devflow#installation')
        );
      }
    });
  }

  // Status Bar
  statusBarProvider = new StatusBarProvider();
  statusBarProvider.activate();
  context.subscriptions.push(statusBarProvider);

  // Tree Views
  const stackTreeProvider = new StackTreeProvider();
  const mrsTreeProvider = new MRsTreeProvider();

  vscode.window.registerTreeDataProvider('devflow.stack', stackTreeProvider);
  vscode.window.registerTreeDataProvider('devflow.mrs', mrsTreeProvider);

  // Register Commands
  const commands: [string, () => Promise<void>][] = [
    ['devflow.push', pushCommand],
    ['devflow.mrReady', mrReadyCommand],
    ['devflow.stackNew', stackNewCommand],
    ['devflow.stackList', stackListCommand],
    ['devflow.jiraCreate', jiraCreateCommand],
    ['devflow.status', statusCommand],
    ['devflow.stop', stopCommand],
    ['devflow.restart', restartCommand],
    ['devflow.mrs', async () => {
      const result = await devflow.mrs();
      if (result.success) {
        const outputChannel = vscode.window.createOutputChannel('DevFlow MRs');
        outputChannel.clear();
        outputChannel.appendLine('=== Open MRs ===\n');
        outputChannel.appendLine(result.stdout || 'No hay MRs abiertas');
        outputChannel.show();
      }
    }],
    ['devflow.stale', async () => {
      const result = await devflow.stale();
      if (result.success) {
        const outputChannel = vscode.window.createOutputChannel('DevFlow Stale');
        outputChannel.clear();
        outputChannel.appendLine('=== Stale MRs ===\n');
        outputChannel.appendLine(result.stdout || 'No hay MRs inactivas');
        outputChannel.show();
      }
    }]
  ];

  for (const [commandId, handler] of commands) {
    context.subscriptions.push(
      vscode.commands.registerCommand(commandId, handler)
    );
  }

  // Refresh commands
  context.subscriptions.push(
    vscode.commands.registerCommand('devflow.refreshStack', () => {
      stackTreeProvider.refresh();
    }),
    vscode.commands.registerCommand('devflow.refreshMRs', () => {
      mrsTreeProvider.refresh();
    }),
    vscode.commands.registerCommand('devflow.refreshStatusBar', () => {
      statusBarProvider.refresh();
    })
  );

  // Watch for git branch changes
  const gitExtension = vscode.extensions.getExtension('vscode.git');
  if (gitExtension) {
    const git = gitExtension.exports.getAPI(1);
    if (git.repositories.length > 0) {
      const repo = git.repositories[0];
      repo.state.onDidChange(() => {
        statusBarProvider.refresh();
        stackTreeProvider.refresh();
      });
    }
  }

  console.log('DevFlow extension activated');
}

export function deactivate(): void {
  if (statusBarProvider) {
    statusBarProvider.dispose();
  }
}
