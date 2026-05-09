export interface Task {
  id: string;
  userId: number;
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

export interface TaskInput {
  weekStart: string;
  day: number;
  subject: string;
  topic: string;
  goal: string;
  keyword: string;
  minutes: number;
}

export interface UserDTO {
  id: number;
  name: string;
  email: string;
  role: string;
  examName: string;
  examDate: string;
}

export interface UserSettings {
  examName: string;
  examDate: string;
}

export interface StudentSummary {
  id: number;
  name: string;
  email: string;
  examName: string;
  examDate: string;
  weeklyRate: number;
  totalRate: number;
}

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
