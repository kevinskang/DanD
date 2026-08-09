import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { Task, TaskInput } from '@/types/task';
import * as api from '@/services/wails';
import { currentWeekStart, prevWeek, nextWeek, todayIndex } from '@/utils/week';
import { useAuthStore } from './auth';

export const useTasksStore = defineStore('tasks', () => {
  const authStore = useAuthStore();
  
  const tasks = ref<Task[]>([]);
  const weekStart = ref(currentWeekStart());
  const loading = ref(false);
  const error = ref<string | null>(null);

  const todayIdx = computed(() => todayIndex(weekStart.value));

  const byDay = computed(() => {
    const map: Record<number, Task[]> = {};
    for (const t of tasks.value) {
      if (!map[t.day]) map[t.day] = [];
      map[t.day].push(t);
    }
    return map;
  });

  const weeklyRate = computed(() => {
    const total = tasks.value.length;
    if (total === 0) return 0;
    const done = tasks.value.filter(t => t.done).length;
    return Math.round((done / total) * 100);
  });

  const totalDoneCount = computed(() => tasks.value.filter(t => t.done).length);

  const totalMinutes = computed(() =>
    tasks.value.reduce((acc, t) => acc + (t.minutes || 60), 0)
  );

  const doneMinutes = computed(() =>
    tasks.value.filter(t => t.done).reduce((acc, t) => acc + (t.minutes || 60), 0)
  );

  const doneHours = computed(() => (doneMinutes.value / 60).toFixed(1));

  const todayTasks = computed(() =>
    todayIdx.value === -1 ? [] : (byDay.value[todayIdx.value] ?? [])
  );

  const todayDoneCount = computed(() => todayTasks.value.filter(t => t.done).length);

  async function loadTasks() {
    if (!authStore.activeExam) return;
    
    loading.value = true;
    error.value = null;
    try {
      tasks.value = await api.getTasks(authStore.activeExam.id, weekStart.value);
    } catch (err: unknown) {
      error.value = err instanceof Error ? err.message : String(err);
    } finally {
      loading.value = false;
    }
  }

  async function setWeek(ws: string) {
    weekStart.value = ws;
    await loadTasks();
  }

  async function goToPrevWeek() {
    await setWeek(prevWeek(weekStart.value));
  }

  async function goToNextWeek() {
    await setWeek(nextWeek(weekStart.value));
  }

  async function toggle(id: string) {
    if (!authStore.activeExam) return;
    try {
      const updated = await api.toggleTask(id, authStore.activeExam.id);
      const idx = tasks.value.findIndex(t => t.id === id);
      if (idx !== -1) tasks.value[idx] = updated;
    } catch (err: unknown) {
      error.value = err instanceof Error ? err.message : String(err);
      throw err;
    }
  }

  async function addTask(input: TaskInput) {
    if (!authStore.activeExam) throw new Error("No active exam");
    try {
      // Ensure examId is set in the input
      const taskInput = { ...input, examId: authStore.activeExam.id };
      const task = await api.addTask(taskInput);
      tasks.value.push(task);
      return task;
    } catch (err: unknown) {
      error.value = err instanceof Error ? err.message : String(err);
      throw err;
    }
  }

  async function updateTask(task: Task) {
    try {
      await api.updateTask(task);
      const idx = tasks.value.findIndex(t => t.id === task.id);
      if (idx !== -1) tasks.value[idx] = { ...task };
    } catch (err: unknown) {
      error.value = err instanceof Error ? err.message : String(err);
      throw err;
    }
  }

  async function removeTask(id: string) {
    if (!authStore.activeExam) return;
    try {
      await api.deleteTask(id, authStore.activeExam.id);
      tasks.value = tasks.value.filter(t => t.id !== id);
    } catch (err: unknown) {
      error.value = err instanceof Error ? err.message : String(err);
      throw err;
    }
  }

  return {
    tasks,
    weekStart,
    loading,
    error,
    todayIdx,
    byDay,
    weeklyRate,
    totalDoneCount,
    totalMinutes,
    doneMinutes,
    doneHours,
    todayTasks,
    todayDoneCount,
    loadTasks,
    setWeek,
    goToPrevWeek,
    goToNextWeek,
    toggle,
    addTask,
    updateTask,
    removeTask,
  };
});

