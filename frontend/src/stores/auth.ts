import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { UserDTO, ExamDTO } from '@/types/task';
import * as api from '@/services/wails';

export const useAuthStore = defineStore('auth', () => {
  const user = ref<UserDTO | null>(null);
  const activeExam = ref<ExamDTO | null>(null);

  const isLoggedIn = computed(() => user.value !== null);
  // Admin is no longer a separate role in local single user mode.
  const isAdmin = computed(() => isLoggedIn.value);

  async function checkInitialSetup() {
    return await api.checkInitialSetup();
  }

  async function loadActiveExam() {
    try {
      activeExam.value = await api.getActiveExam();
    } catch {
      activeExam.value = null;
    }
  }

  async function init() {
    try {
      const current = await api.getCurrentUser();
      user.value = current;
      await loadActiveExam();
    } catch {
      user.value = null;
      activeExam.value = null;
    }
  }

  async function login(password: string) {
    const dto = await api.login(password);
    user.value = dto;
    await loadActiveExam();
    return dto;
  }

  async function setupUser(email: string, password: string, examTitle: string, examDate: string) {
    const dto = await api.setupUser(email, password, examTitle, examDate);
    user.value = dto;
    await loadActiveExam();
    return dto;
  }

  async function logout() {
    await api.logout();
    user.value = null;
    activeExam.value = null;
  }

  function updateUser(partial: Partial<UserDTO>) {
    if (user.value) {
      user.value = { ...user.value, ...partial };
    }
  }

  return { user, activeExam, isLoggedIn, isAdmin, checkInitialSetup, init, login, setupUser, logout, updateUser, loadActiveExam };
});

