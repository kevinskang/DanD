import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { Task, TaskInput } from '@/types/task';
import * as api from '@/services/wails';
import { currentWeekStart, prevWeek, nextWeek, todayIndex } from '@/utils/week';

export const useTasksStore = defineStore('tasks', () => {
  const tasks = ref<Task[]>([]);
  const weekStart = ref(currentWeekStart());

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

  const todayTasks = computed(() =>
    todayIdx.value === -1 ? [] : (byDay.value[todayIdx.value] ?? [])
  );

  const todayDoneCount = computed(() => todayTasks.value.filter(t => t.done).length);

  async function loadTasks() {
    tasks.value = await api.getTasks(weekStart.value);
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
    const updated = await api.toggleTask(id);
    const idx = tasks.value.findIndex(t => t.id === id);
    if (idx !== -1) tasks.value[idx] = updated;
  }

  async function addTask(input: TaskInput) {
    const task = await api.addTask(input);
    tasks.value.push(task);
    return task;
  }

  async function updateTask(task: Task) {
    await api.updateTask(task);
    const idx = tasks.value.findIndex(t => t.id === task.id);
    if (idx !== -1) tasks.value[idx] = { ...task };
  }

  async function removeTask(id: string) {
    await api.deleteTask(id);
    tasks.value = tasks.value.filter(t => t.id !== id);
  }

  return {
    tasks,
    weekStart,
    todayIdx,
    byDay,
    weeklyRate,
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
