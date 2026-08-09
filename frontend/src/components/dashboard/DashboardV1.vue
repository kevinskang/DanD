<script setup lang="ts">
import { computed, onMounted } from 'vue';
import AppTopBar from '@/components/shared/AppTopBar.vue';
import AppSideNav from '@/components/shared/AppSideNav.vue';
import AppIcon from '@/components/shared/AppIcon.vue';
import StatCard from './StatCard.vue';
import BarChart from './BarChart.vue';
import LineChart from './LineChart.vue';
import { useTasksStore } from '@/stores/tasks';
import { useSubjectsStore } from '@/stores/subjects';
import { weekDays, weekLabel } from '@/utils/week';

const store = useTasksStore();
const subjectsStore = useSubjectsStore();
const getSubjectStyle = subjectsStore.getStyle;
const DOW = ['월', '화', '수', '목', '금', '토', '일'];

const currentWeekTitle = computed(() => weekLabel(store.weekStart));

const weekData = computed(() =>
  weekDays(store.weekStart).map((_, i) => {
    const dt = store.tasks.filter(t => t.day === i);
    return { label: DOW[i], value: dt.filter(t => t.done).length, planned: dt.length };
  }),
);

const subjectData = computed(() =>
  subjectsStore.names.map(sub => {
    const arr = store.tasks.filter(t => t.subject === sub);
    return { label: sub, value: arr.filter(x => x.done).length, planned: arr.length };
  }),
);

const trend = [
  { label: '13주', value: 62 },
  { label: '14주', value: 70 },
  { label: '15주', value: 65 },
  { label: '16주', value: 74 },
  { label: '17주', value: 71 },
  { label: '18주', value: 78 },
];

const totalDone = computed(() => store.totalDoneCount);
const doneHours = computed(() => store.doneHours);
const activeDaysCount = computed(() => {
  const daysWithDone = Object.values(store.byDay).filter(tasks => tasks.some(t => t.done)).length;
  return daysWithDone > 0 ? daysWithDone : (totalDone.value > 0 ? 1 : 0);
});

const insights = [
  { icon: 'arrow-up', color: 'var(--dand-green)', title: '민법·민소법 강세', body: '해당 과목 수행률이 90% 이상으로 가장 안정적입니다.' },
  { icon: 'arrow-down', color: 'var(--dand-red)', title: '상법 학습량 부족', body: '3개 Task 중 1개만 완료되었습니다. 보충 학습을 권장합니다.' },
  { icon: 'sparkle', color: 'var(--dand-purple)', title: 'AI 추천', body: '죄수론 심화·하자의 승계 등 4건의 연관 Task가 준비되어 있습니다.' },
] as const;

onMounted(() => store.loadTasks());
</script>

<template>
  <div class="dand dand-shell with-sidebar" style="height:100vh;">
    <AppTopBar active="대시보드" />
    <AppSideNav active="진척도 대시보드" />
    <main style="display:flex;flex-direction:column;min-width:0;background:var(--bg-soft);overflow:auto;">
      <!-- Header -->
      <div style="padding:24px 32px;border-bottom:1px solid var(--border);background:var(--surface);display:flex;align-items:center;gap:16px;">
        <div>
          <h1 style="font-size:24px;font-weight:800;letter-spacing:-0.03em;margin:0;">진척도 대시보드</h1>
          <div style="font-size:13px;color:var(--text-3);margin-top:4px;">{{ currentWeekTitle }}</div>
        </div>
        <div style="margin-left:auto;display:flex;gap:8px;align-items:center;">
          <div class="dand-chip" style="background:var(--gray-100);"><AppIcon name="calendar" :size="12" /> 이번 주</div>
          <button class="dand-btn dand-btn-soft" style="height:34px;" @click="store.goToPrevWeek"><AppIcon name="chevron-left" :size="14" /> 이전 주</button>
          <button class="dand-btn dand-btn-soft" style="height:34px;" @click="store.goToNextWeek">다음 주 <AppIcon name="chevron-right" :size="14" /></button>
        </div>
      </div>

      <div style="padding:32px;display:flex;flex-direction:column;gap:24px;">
        <!-- Stat cards -->
        <div style="display:grid;grid-template-columns:repeat(4,1fr);gap:16px;">
          <StatCard label="주간 수행률" :value="store.weeklyRate" unit="%" :delta="7" icon="target" color="#1A73E8" />
          <StatCard label="완료 Task" :value="totalDone" :unit="`/ ${store.tasks.length}`" :delta="12" icon="check" color="#34A853" />
          <StatCard label="누적 학습 시간" :value="doneHours" unit="시간" :delta="2" icon="clock" color="#FBBC04" />
          <StatCard label="학습 실천일" :value="activeDaysCount" unit="일" :delta="1" icon="flame" color="#EA4335" />
        </div>

        <!-- Bar + Line charts -->
        <div style="display:grid;grid-template-columns:1.4fr 1fr;gap:16px;">
          <div class="dand-card" style="padding:24px;">
            <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px;">
              <div>
                <div style="font-size:16px;font-weight:700;">요일별 수행률</div>
                <div style="font-size:12px;color:var(--text-3);margin-top:2px;">계획 대비 완료된 Task 비율</div>
              </div>
              <div style="display:flex;gap:12px;font-size:11px;color:var(--text-3);">
                <span style="display:flex;align-items:center;gap:4px;"><span style="width:10px;height:10px;background:var(--dand-blue);border-radius:2px;"></span>완료</span>
                <span style="display:flex;align-items:center;gap:4px;"><span style="width:10px;height:10px;background:var(--gray-200);border-radius:2px;"></span>계획</span>
              </div>
            </div>
            <BarChart :data="weekData" :height="240" />
          </div>
          <div class="dand-card" style="padding:24px;">
            <div style="display:flex;align-items:center;justify-content:space-between;margin-bottom:8px;">
              <div>
                <div style="font-size:16px;font-weight:700;">주차별 수행률 추이</div>
                <div style="font-size:12px;color:var(--text-3);margin-top:2px;">최근 6주</div>
              </div>
              <span class="dand-chip" style="background:var(--dand-green-50);color:#1E7E3E;">
                <AppIcon name="arrow-up" :size="11" color="#1E7E3E" /> +7%
              </span>
            </div>
            <LineChart :data="trend" :height="240" />
          </div>
        </div>

        <!-- Subject breakdown + Insights -->
        <div style="display:grid;grid-template-columns:1.4fr 1fr;gap:16px;">
          <div class="dand-card" style="padding:24px;">
            <div style="font-size:16px;font-weight:700;margin-bottom:4px;">과목별 수행률</div>
            <div style="font-size:12px;color:var(--text-3);">이번 주 계획 대비 완료</div>
            <div style="display:flex;flex-direction:column;gap:12px;margin-top:18px;">
              <div v-for="d in subjectData" :key="d.label" style="display:grid;grid-template-columns:90px 1fr 80px;gap:12px;align-items:center;">
                <div style="font-size:13px;font-weight:600;">{{ d.label }}</div>
                <div style="height:14px;background:var(--gray-100);border-radius:999px;overflow:hidden;position:relative;">
                  <div :style="{
                    width:`${d.planned ? Math.round(d.value/d.planned*100) : 0}%`,
                    height:'100%',
                    background: getSubjectStyle(d.label).color,
                    borderRadius:'999px', transition:'width .6s',
                  }"></div>
                </div>
                <div style="font-size:12px;color:var(--text-3);text-align:right;">
                  <span style="font-weight:700;color:var(--text);">{{ d.value }}/{{ d.planned }}</span>
                  <span :style="{
                    marginLeft:'6px', fontWeight:'700',
                    color: d.planned && d.value/d.planned >= 0.8 ? 'var(--dand-green)' : (d.planned && d.value/d.planned >= 0.5 ? 'var(--dand-blue)' : 'var(--dand-red)'),
                  }">{{ d.planned ? Math.round(d.value/d.planned*100) : 0 }}%</span>
                </div>
              </div>
            </div>
          </div>

          <div class="dand-card" style="padding:24px;display:flex;flex-direction:column;gap:14px;">
            <div style="font-size:16px;font-weight:700;">이번 주 인사이트</div>
            <!-- Insight items -->
            <div v-for="insight in insights" :key="insight.title"
              style="display:flex;align-items:flex-start;gap:12px;padding:12px 14px;background:var(--gray-50);border-radius:10px;"
            >
              <div style="width:28px;height:28px;border-radius:8px;background:#fff;display:grid;place-items:center;flex-shrink:0;">
                <AppIcon :name="insight.icon" :size="14" :color="insight.color" />
              </div>
              <div>
                <div style="font-size:13px;font-weight:700;">{{ insight.title }}</div>
                <div style="font-size:12px;color:var(--text-3);margin-top:2px;line-height:1.5;">{{ insight.body }}</div>
              </div>
            </div>
          </div>
        </div>
      </div>
    </main>
  </div>
</template>
