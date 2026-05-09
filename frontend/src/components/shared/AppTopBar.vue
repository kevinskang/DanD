<script setup lang="ts">
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import AppIcon from './AppIcon.vue';
import { useAuthStore } from '@/stores/auth';
import { ddayLabel } from '@/utils/week';

const router = useRouter();
const auth = useAuthStore();

const userName = computed(() => auth.user?.name ?? '');
const userRole = computed(() => auth.user?.role === 'admin' ? '관리자' : '수험생');
const dday = computed(() => auth.user?.examDate ? ddayLabel(auth.user.examDate) : '');
const examName = computed(() => auth.user?.examName ?? '');

const navItems = [
  { label: '캘린더', route: '/calendar' },
  { label: 'Task', route: '/today' },
  { label: '대시보드', route: '/dashboard' },
  { label: '관리자', route: '/admin', adminOnly: true },
];

defineProps<{ active?: string }>();

async function handleLogout() {
  await auth.logout();
  router.push('/login');
}
</script>

<template>
  <div class="dand-topbar">
    <div class="dand-logo">
      <div class="dand-logo-mark"></div>
      <span>DanD</span>
      <span v-if="dday" style="font-size:11px;color:var(--text-muted);font-weight:500;margin-left:4px;padding:2px 6px;background:var(--gray-100);border-radius:4px;">
        {{ examName || '시험' }} {{ dday }}
      </span>
    </div>
    <nav class="dand-nav">
      <a
        v-for="item in navItems.filter(n => !n.adminOnly || auth.isAdmin)"
        :key="item.label"
        :class="{ active: item.label === active }"
        @click="router.push(item.route)"
      >{{ item.label }}</a>
    </nav>
    <div style="margin-left:12px;flex:0 1 320px;display:flex;align-items:center;gap:8px;background:var(--gray-100);border-radius:999px;padding:8px 14px;color:var(--text-3);font-size:13px;">
      <AppIcon name="search" :size="16" />
      <span>주제, 키워드 검색</span>
    </div>
    <div class="dand-topbar-right">
      <button class="dand-iconbtn" @click="router.push('/settings')"><AppIcon name="settings" :size="18" /></button>
      <div style="width:1px;height:22px;background:var(--border);margin:0 4px;"></div>
      <div style="display:flex;align-items:center;gap:10px;">
        <div style="text-align:right;line-height:1.15;">
          <div style="font-size:13px;font-weight:600;">{{ userName }}</div>
          <div style="font-size:11px;color:var(--text-muted);">{{ userRole }}</div>
        </div>
        <div class="dand-avatar">{{ userName.slice(1, 2) || '?' }}</div>
      </div>
      <button class="dand-iconbtn" title="로그아웃" @click="handleLogout"><AppIcon name="logout" :size="18" /></button>
    </div>
  </div>
</template>
