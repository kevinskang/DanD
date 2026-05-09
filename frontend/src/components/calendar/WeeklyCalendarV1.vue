<script setup lang="ts">
import { computed, onMounted } from 'vue';
import AppTopBar from '@/components/shared/AppTopBar.vue';
import AppSideNav from '@/components/shared/AppSideNav.vue';
import WeeklyToolbar from './WeeklyToolbar.vue';
import AISidePanel from '@/components/ai/AISidePanel.vue';
import AppIcon from '@/components/shared/AppIcon.vue';
import { useTasksStore } from '@/stores/tasks';
import { useUIStore } from '@/stores/ui';
import { useSubjectsStore } from '@/stores/subjects';
import { weekDays } from '@/utils/week';

const store = useTasksStore();
const ui = useUIStore();
const subjectsStore = useSubjectsStore();
const getSubjectStyle = subjectsStore.getStyle;

const DOW = ['월', '화', '수', '목', '금', '토', '일'];

const days = computed(() => {
  const labels = weekDays(store.weekStart);
  return labels.map((date, i) => ({ date, dow: DOW[i], i }));
});

const tasksByDay = computed(() =>
  days.value.map(d => store.byDay[d.i] ?? [])
);

onMounted(() => store.loadTasks());
</script>

<template>
  <div class="dand dand-shell with-sidebar" style="height:100vh;">
    <AppTopBar active="캘린더" />
    <AppSideNav active="주간 캘린더" />
    <main style="display:flex;flex-direction:column;min-width:0;background:var(--bg-soft);">
      <WeeklyToolbar />
      <div style="display:flex;min-height:0;flex:1;overflow:hidden;">
        <div style="flex:1;padding:20px 32px 32px;overflow:auto;">
          <div style="display:grid;grid-template-columns:repeat(7,1fr);gap:12px;min-height:100%;">
            <div
              v-for="(d, i) in days"
              :key="d.date"
              :style="{
                background: 'var(--surface)',
                borderRadius: '12px',
                border: i === store.todayIdx ? '1.5px solid var(--dand-blue)' : '1px solid var(--border)',
                boxShadow: i === store.todayIdx ? '0 0 0 4px var(--dand-blue-50)' : 'none',
                display: 'flex', flexDirection: 'column', overflow: 'hidden', cursor: 'pointer',
              }"
            >
              <!-- Day header -->
              <div style="padding:12px 14px 10px;display:flex;align-items:center;gap:8px;border-bottom:1px solid var(--border);">
                <div :style="{
                  width:'30px', height:'30px', borderRadius:'50%', display:'grid', placeItems:'center',
                  background: i === store.todayIdx ? 'var(--dand-blue)' : 'transparent',
                  color: i === store.todayIdx ? '#fff' : (i === 5 ? 'var(--dand-blue)' : (i === 6 ? 'var(--dand-red)' : 'var(--text)')),
                  fontWeight:'700', fontSize:'15px',
                }">{{ d.date.split('/')[1] }}</div>
                <div style="display:flex;flex-direction:column;">
                  <div style="font-size:12px;color:var(--text-3);font-weight:600;">{{ d.dow }}요일</div>
                  <div style="font-size:10px;color:var(--text-muted);">
                    {{ tasksByDay[i].filter(t => t.done).length }}/{{ tasksByDay[i].length }} 완료
                  </div>
                </div>
                <div :style="{
                  marginLeft:'auto', fontSize:'11px', fontWeight:'700',
                  color: tasksByDay[i].length && tasksByDay[i].filter(t=>t.done).length === tasksByDay[i].length
                    ? 'var(--dand-green)' : (tasksByDay[i].filter(t=>t.done).length / (tasksByDay[i].length || 1) >= 0.5 ? 'var(--dand-blue)' : 'var(--text-muted)'),
                }">
                  {{ tasksByDay[i].length ? Math.round(tasksByDay[i].filter(t=>t.done).length / tasksByDay[i].length * 100) : 0 }}%
                </div>
              </div>
              <!-- Progress bar -->
              <div style="height:3px;background:var(--gray-100);">
                <div :style="{
                  height:'100%',
                  width: tasksByDay[i].length ? `${Math.round(tasksByDay[i].filter(t=>t.done).length / tasksByDay[i].length * 100)}%` : '0%',
                  background: tasksByDay[i].filter(t=>t.done).length === tasksByDay[i].length && tasksByDay[i].length > 0 ? 'var(--dand-green)' : 'var(--dand-blue)',
                }"></div>
              </div>
              <!-- Tasks -->
              <div style="padding:10px;display:flex;flex-direction:column;gap:8px;flex:1;overflow:hidden;">
                <div
                  v-for="t in tasksByDay[i]"
                  :key="t.id"
                  :style="{
                    border: '1px solid var(--border)',
                    borderLeft: `3px solid ${getSubjectStyle(t.subject).color}`,
                    borderRadius: '8px', padding: '8px 10px',
                    background: t.done ? 'var(--gray-50)' : '#fff',
                    opacity: t.done ? 0.7 : 1, cursor: 'pointer',
                    display:'flex', flexDirection:'column', gap:'4px',
                  }"
                  @click.stop="store.toggle(t.id)"
                >
                  <div style="display:flex;align-items:center;gap:6px;">
                    <div :style="{
                      width:'14px', height:'14px', borderRadius:'4px', flexShrink:'0',
                      border: t.done ? 'none' : `1.5px solid ${getSubjectStyle(t.subject).color}`,
                      background: t.done ? getSubjectStyle(t.subject).color : 'transparent',
                      display:'grid', placeItems:'center',
                    }">
                      <AppIcon v-if="t.done" name="check" :size="10" color="#fff" />
                    </div>
                    <div :style="{ fontSize:'10px', fontWeight:'700', color: getSubjectStyle(t.subject).color, textTransform:'uppercase', letterSpacing:'0.04em' }">{{ t.subject }}</div>
                    <div style="margin-left:auto;font-size:10px;color:var(--text-muted);font-weight:600;">{{ t.minutes }}분</div>
                  </div>
                  <div :style="{ fontSize:'12px', fontWeight:'600', color:'var(--text)', lineHeight:'1.35', textDecoration: t.done ? 'line-through' : 'none' }">{{ t.topic }}</div>
                  <div style="font-size:10.5px;color:var(--text-3);line-height:1.4;overflow:hidden;display:-webkit-box;-webkit-line-clamp:2;-webkit-box-orient:vertical;">{{ t.goal }}</div>
                </div>
                <!-- AI button for today -->
                <button
                  v-if="i === store.todayIdx"
                  style="margin-top:auto;border:1px dashed var(--dand-blue-100);background:var(--dand-blue-50);color:var(--dand-blue);border-radius:8px;padding:8px 10px;font-size:11px;font-weight:600;cursor:pointer;display:flex;align-items:center;justify-content:center;gap:6px;"
                  @click.stop="ui.aiPanelOpen = true"
                >
                  <AppIcon name="sparkle" :size="12" color="var(--dand-blue)" /> AI 추천 보기
                </button>
              </div>
            </div>
          </div>
        </div>
        <AISidePanel v-if="ui.aiPanelOpen" />
      </div>
    </main>
  </div>
</template>
