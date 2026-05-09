import { defineStore } from 'pinia';
import { ref, computed } from 'vue';
import type { UserDTO } from '@/types/task';
import * as api from '@/services/wails';

export const useAuthStore = defineStore('auth', () => {
  const user = ref<UserDTO | null>(null);

  const isLoggedIn = computed(() => user.value !== null);
  const isAdmin = computed(() => user.value?.role === 'admin');

  async function init() {
    try {
      const current = await api.getCurrentUser();
      user.value = current;
    } catch {
      user.value = null;
    }
  }

  async function login(email: string, password: string) {
    const dto = await api.login(email, password);
    user.value = dto;
    return dto;
  }

  async function register(name: string, email: string, password: string) {
    const dto = await api.register(name, email, password);
    user.value = dto;
    return dto;
  }

  async function logout() {
    await api.logout();
    user.value = null;
  }

  function updateUser(partial: Partial<UserDTO>) {
    if (user.value) {
      user.value = { ...user.value, ...partial };
    }
  }

  return { user, isLoggedIn, isAdmin, init, login, register, logout, updateUser };
});
