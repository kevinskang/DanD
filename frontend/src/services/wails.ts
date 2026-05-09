import type { Task, TaskInput, UserDTO, UserSettings, StudentSummary } from '@/types/task';

// eslint-disable-next-line @typescript-eslint/no-explicit-any
const go = (window as any)?.['go']?.['main']?.['App'];

function call<T>(method: string, ...args: unknown[]): Promise<T> {
  return go[method](...args) as Promise<T>;
}

// ─── Auth ─────────────────────────────────────────────────────────────────────

export const register = (name: string, email: string, password: string) =>
  call<UserDTO>('Register', name, email, password);

export const login = (email: string, password: string) =>
  call<UserDTO>('Login', email, password);

export const logout = () => call<void>('Logout');

export const getCurrentUser = () => call<UserDTO | null>('GetCurrentUser');

// ─── Tasks ────────────────────────────────────────────────────────────────────

export const getTasks = (weekStart: string) =>
  call<Task[]>('GetTasks', weekStart);

export const addTask = (input: TaskInput) =>
  call<Task>('AddTask', input);

export const updateTask = (task: Task) =>
  call<void>('UpdateTask', task);

export const deleteTask = (id: string) =>
  call<void>('DeleteTask', id);

export const toggleTask = (id: string) =>
  call<Task>('ToggleTask', id);

// ─── Settings ─────────────────────────────────────────────────────────────────

export const getSettings = () =>
  call<UserSettings>('GetSettings');

export const saveSettings = (examName: string, examDate: string) =>
  call<void>('SaveSettings', examName, examDate);

export const changePassword = (currentPassword: string, newPassword: string) =>
  call<void>('ChangePassword', currentPassword, newPassword);

// ─── Admin ────────────────────────────────────────────────────────────────────

export const adminGetAllStudents = (weekStart: string) =>
  call<StudentSummary[]>('AdminGetAllStudents', weekStart);

export const adminGetStudentTasks = (userID: number, weekStart: string) =>
  call<Task[]>('AdminGetStudentTasks', userID, weekStart);
