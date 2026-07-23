import * as vscode from 'vscode';
import { exec } from 'child_process';
import { promisify } from 'util';

const execAsync = promisify(exec);

export interface DevflowResult {
  stdout: string;
  stderr: string;
  success: boolean;
}

export async function runDevflow(args: string[], cwd?: string): Promise<DevflowResult> {
  const config = vscode.workspace.getConfiguration('devflow');
  const cliPath = config.get<string>('cliPath', 'devflow');

  const workspaceFolder = cwd || vscode.workspace.workspaceFolders?.[0]?.uri.fsPath;

  if (!workspaceFolder) {
    return { stdout: '', stderr: 'No workspace folder open', success: false };
  }

  try {
    const { stdout, stderr } = await execAsync(`${cliPath} ${args.join(' ')}`, {
      cwd: workspaceFolder,
      env: { ...process.env }
    });
    return { stdout, stderr, success: true };
  } catch (error: any) {
    return {
      stdout: error.stdout || '',
      stderr: error.stderr || error.message,
      success: false
    };
  }
}

export async function push(target?: string, description?: string): Promise<DevflowResult> {
  const args = ['push'];
  if (target) args.push('-t', target);
  if (description) args.push('-d', `"${description}"`);
  return runDevflow(args);
}

export async function mrReady(): Promise<DevflowResult> {
  return runDevflow(['mr', 'ready']);
}

export async function stackNew(branchName: string): Promise<DevflowResult> {
  return runDevflow(['stack', 'new', branchName]);
}

export async function stackList(): Promise<DevflowResult> {
  return runDevflow(['stack', 'list']);
}

export async function jiraCreate(title?: string): Promise<DevflowResult> {
  const args = ['jira', 'create'];
  if (title) args.push(`"${title}"`);
  return runDevflow(args);
}

export async function status(): Promise<DevflowResult> {
  return runDevflow(['status']);
}

export async function stop(): Promise<DevflowResult> {
  return runDevflow(['stop']);
}

export async function restart(): Promise<DevflowResult> {
  return runDevflow(['restart']);
}

export async function mrs(): Promise<DevflowResult> {
  return runDevflow(['mrs']);
}

export async function stale(): Promise<DevflowResult> {
  return runDevflow(['stale']);
}
