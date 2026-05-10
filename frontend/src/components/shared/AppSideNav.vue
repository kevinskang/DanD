<script setup lang="ts">
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import AppIcon from './AppIcon.vue';
import { useTasksStore } from '@/stores/tasks';
import { useAuthStore } from '@/stores/auth';
import { ddayLabel, dday } from '@/utils/week';
import { format, parseISO } from 'date-fns';

const props = withDefaults(defineProps<{ active?: string }>(), {
  active: '주간 캘린더',
});

const router = useRouter();
const tasksStore = useTasksStore();
const auth = useAuthStore();
type IconName = InstanceType<typeof AppIcon>['$props']['name'];
interface NavItem {
  name: string;
  icon: IconName;
  route: string;
}

const weeklyRate = computed(() => tasksStore.weeklyRate);
const todayRemaining = computed(() =>
  tasksStore.todayTasks.length - tasksStore.todayDoneCount,
);

const ddayNum = computed(() => auth.user?.examDate ? dday(auth.user.examDate) : null);
const ddayStr = computed(() => auth.user?.examDate ? ddayLabel(auth.user.examDate) : '');
const examName = computed(() => auth.user?.examName || '시험');
const examDateLabel = computed(() => {
  if (!auth.user?.examDate) return '';
  try {
    return format(parseISO(auth.user.examDate), 'yyyy년 M월 d일');
  } catch {
    return auth.user.examDate;
  }
});

const mainItems: NavItem[] = [
  { name: '주간 캘린더', icon: 'calendar', route: '/calendar' },
  { name: '오늘의 Task', icon: 'list', route: '/today' },
  { name: '진척도 대시보드', icon: 'chart', route: '/dashboard' },
] ;

const myItems = computed<NavItem[]>(() => {
  const items: NavItem[] = [{ name: '설정', icon: 'settings', route: '/settings' }];
  if (auth.isAdmin) {
    items.push({ name: '관리자', icon: 'users', route: '/admin' });
  }
  return items;
});
</script>

<template>
  <aside class="dand-side">
    <div style="margin:4px 8px 12px;padding:14px;border-radius:12px;background:linear-gradient(135deg,#E8F0FE 0%,#F3E8FD 100%);position:relative;overflow:hidden;">
      <div style="font-size:11px;font-weight:600;color:var(--dand-blue);letter-spacing:0.04em;">{{ examName }}</div>
      <div style="font-size:24px;font-weight:800;color:var(--text);letter-spacing:-0.03em;margin-top:2px;">
        {{ ddayStr || '-' }}
      </div>
      <div v-if="examDateLabel" style="font-size:12px;color:var(--text-3);margin-top:2px;">{{ examDateLabel }}</div>
      <div v-else style="font-size:12px;color:var(--text-3);margin-top:2px;">설정에서 시험 날짜를 입력하세요</div>
    </div>

    <div class="dand-side-section">학습</div>
    <div
      v-for="item in mainItems"
      :key="item.name"
      class="dand-side-item"
      :class="{ active: item.name === props.active }"
      @click="router.push(item.route)"
    >
      <AppIcon :name="item.icon" :size="18" />
      <span>{{ item.name }}</span>
      <span
        v-if="item.name === '오늘의 Task' && todayRemaining > 0"
        style="margin-left:auto;font-size:11px;font-weight:600;padding:2px 8px;background:var(--dand-blue-50);color:var(--dand-blue);border-radius:999px;"
      >{{ todayRemaining }}</span>
    </div>

    <div class="dand-side-section" style="margin-top:8px;">내 학습</div>
    <div
      v-for="item in myItems"
      :key="item.name"
      class="dand-side-item"
      @click="router.push(item.route)"
    >
      <AppIcon :name="item.icon" :size="18" />
      <span>{{ item.name }}</span>
    </div>

    <div style="margin-top:auto;padding:12px 8px 0;">
      <div style="padding:12px;border-radius:12px;background:var(--gray-50);border:1px solid var(--border);display:flex;flex-direction:column;gap:6px;">
        <div style="font-size:11px;color:var(--text-muted);font-weight:600;letter-spacing:0.04em;">이번 주 수행률</div>
        <div style="font-size:22px;font-weight:800;letter-spacing:-0.02em;">
          {{ weeklyRate }}<span style="font-size:13px;color:var(--text-3);font-weight:600;">%</span>
        </div>
        <div style="height:4px;background:var(--gray-200);border-radius:999px;overflow:hidden;">
          <div :style="{ height: '100%', width: `${weeklyRate}%`, background: 'var(--dand-green)', borderRadius: '999px' }"></div>
        </div>
      </div>
    </div>
  </aside>
</template>
