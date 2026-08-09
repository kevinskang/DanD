import type { Task, TaskInput, UserDTO, ExamDTO } from '@/types/task';

// Dynamically resolve Wails backend App object at invocation time
function getApp(): Record<string, (...args: unknown[]) => Promise<unknown>> | undefined {
  // eslint-disable-next-line @typescript-eslint/no-explicit-any
  return (window as any)?.['go']?.['main']?.['App'];
}

function call<T>(method: string, ...args: unknown[]): Promise<T> {
  const app = getApp();
  if (!app || typeof app[method] !== 'function') {
    return Promise.reject(new Error(`Wails method '${method}' is not available in current runtime environment`));
  }
  return app[method](...args) as Promise<T>;
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

export const checkInitialSetup = () =>
  call<boolean>('CheckInitialSetup');

export const setupUser = (email: string, password: string, examTitle: string, examTargetDate: string) =>
  call<UserDTO>('SetupUser', email, password, examTitle, examTargetDate);

export const login = (password: string) =>
  call<UserDTO>('Login', password);

export const logout = () => call<void>('Logout');

export const getCurrentUser = () => call<UserDTO | null>('GetCurrentUser');

export const changePassword = (currentPassword: string, newPassword: string) =>
  call<void>('ChangePassword', currentPassword, newPassword);

// ─── Exams ────────────────────────────────────────────────────────────────────

export const getActiveExam = () => call<ExamDTO>('GetActiveExam');

export const updateExam = (examID: number, title: string, targetDate: string) =>
  call<void>('UpdateExam', examID, title, targetDate);

// ─── Tasks ────────────────────────────────────────────────────────────────────

export const getTasks = (examID: number, weekStart: string) =>
  call<Task[]>('GetTasks', examID, weekStart);

export const addTask = (input: TaskInput) =>
  call<Task>('AddTask', input);

export const updateTask = (task: Task) =>
  call<void>('UpdateTask', task);

export const deleteTask = (id: string, examID: number) =>
  call<void>('DeleteTask', id, examID);

export const toggleTask = (id: string, examID: number) =>
  call<Task>('ToggleTask', id, examID);

