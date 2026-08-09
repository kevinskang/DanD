export interface UserDTO {
  id: number;
  email: string;
}

export interface ExamDTO {
  id: number;
  title: string;
  targetDate: string;
  isActive: boolean;
}

export interface Task {
  id: string;
  examId: number;
  weekStart: string;
  day: number;
  subject: string;
  topic: string;
  goal: string;
  keyword: string;
  minutes: number;
  done: boolean;
  createdAt: string;
}

export type TaskInput = Omit<Task, 'id' | 'done' | 'createdAt' | 'examId'>;

export interface AISuggestion {
  id: string;
  subject: string;
  topic: string;
  reason: string;
  keyword: string;
  minutes: number;
  confidence: number;
  refs: string[];
  isMaterial?: boolean;
}
