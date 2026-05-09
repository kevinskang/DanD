import { createRouter, createWebHashHistory } from 'vue-router';
import WeeklyCalendarV1 from '@/components/calendar/WeeklyCalendarV1.vue';
import DailyTasksV1 from '@/components/tasks/DailyTasksV1.vue';
import DashboardV1 from '@/components/dashboard/DashboardV1.vue';
import AdminDashboard from '@/components/admin/AdminDashboard.vue';
import LoginView from '@/views/LoginView.vue';
import RegisterView from '@/views/RegisterView.vue';
import SettingsView from '@/views/SettingsView.vue';

const router = createRouter({
  history: createWebHashHistory(),
  routes: [
    { path: '/login', component: LoginView, meta: { public: true } },
    { path: '/register', component: RegisterView, meta: { public: true } },
    { path: '/', redirect: '/calendar' },
    { path: '/calendar', component: WeeklyCalendarV1 },
    { path: '/today', component: DailyTasksV1 },
    { path: '/dashboard', component: DashboardV1 },
    { path: '/settings', component: SettingsView },
    { path: '/admin', component: AdminDashboard, meta: { admin: true } },
  ],
});

router.beforeEach(async (to) => {
  const { useAuthStore } = await import('@/stores/auth');
  const auth = useAuthStore();

  if (!auth.isLoggedIn) {
    await auth.init();
  }

  if (to.meta.public) return true;

  if (!auth.isLoggedIn) {
    return { path: '/login', query: { redirect: to.fullPath } };
  }

  if (to.meta.admin && !auth.isAdmin) {
    return { path: '/calendar' };
  }

  return true;
});

export default router;
