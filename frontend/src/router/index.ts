import { createRouter, createWebHashHistory } from 'vue-router';
import WeeklyCalendarV1 from '@/components/calendar/WeeklyCalendarV1.vue';
import DailyTasksV1 from '@/components/tasks/DailyTasksV1.vue';
import DashboardV1 from '@/components/dashboard/DashboardV1.vue';
import LoginView from '@/views/LoginView.vue';
import SetupView from '@/views/SetupView.vue';
import SettingsView from '@/views/SettingsView.vue';

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/setup', component: SetupView, meta: { public: true, setup: true } },
    { path: '/login', component: LoginView, meta: { public: true } },
    { path: '/', redirect: '/calendar' },
    { path: '/calendar', component: WeeklyCalendarV1 },
    { path: '/today', component: DailyTasksV1 },
    { path: '/dashboard', component: DashboardV1 },
    { path: '/settings', component: SettingsView },
  ],
});

router.beforeEach(async (to) => {
  const { useAuthStore } = await import('@/stores/auth');
  const auth = useAuthStore();

  const needsSetup = await auth.checkInitialSetup();
  if (needsSetup && !to.meta.setup) {
    return { path: '/setup' };
  }

  if (!auth.isLoggedIn && !needsSetup) {
    await auth.init();
  }

  if (to.meta.public) return true;

  if (!auth.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } };
  }

  return true;
});

export default router;
