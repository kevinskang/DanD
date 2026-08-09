<script setup lang="ts">
import { computed, reactive, onMounted } from 'vue';
import { format, parseISO, addDays } from 'date-fns';
import AppTopBar from '@/components/shared/AppTopBar.vue';
import AppSideNav from '@/components/shared/AppSideNav.vue';
import AppIcon from '@/components/shared/AppIcon.vue';
import ProgressRing from '@/components/shared/ProgressRing.vue';
import TaskCard from './TaskCard.vue';
import { useTasksStore } from '@/stores/tasks';
import { useAuthStore } from '@/stores/auth';
import { useSubjectsStore } from '@/stores/subjects';
import { ddayLabel, weekDays } from '@/utils/week';

const store = useTasksStore();
const auth = useAuthStore();
const subjectsStore = useSubjectsStore();

const DOW = ['월', '화', '수', '목', '금', '토', '일'];
const dayIdx = computed(() => store.todayIdx);

const todayDate = computed(() => {
  if (dayIdx.value < 0) return format(new Date(), 'yyyy년 M월 d일');
  const monday = parseISO(store.weekStart);
  return format(addDays(monday, dayIdx.value), 'yyyy년 M월 d일');
});
const todayDow = computed(() => dayIdx.value >= 0 ? DOW[dayIdx.value] : '');
const dday = computed(() => auth.activeExam?.targetDate ? ddayLabel(auth.activeExam.targetDate) : '');
const examName = computed(() => auth.activeExam?.title || '시험');

const dayTasks = computed(() => store.todayTasks);
const done = computed(() => dayTasks.value.filter(t => t.done).length);
const pct = computed(() => dayTasks.value.length ? Math.round(done.value / dayTasks.value.length * 100) : 0);
const totalMin = computed(() => dayTasks.value.reduce((s, t) => s + t.minutes, 0));
const doneMin = computed(() => dayTasks.value.filter(t => t.done).reduce((s, t) => s + t.minutes, 0));

const draft = reactive({ subject: '민법', topic: '', goal: '', keyword: '', minutes: 60 });

async function addTask() {
  if (!draft.topic.trim()) return;
  await store.addTask({
    weekStart: store.weekStart,
    day: dayIdx.value >= 0 ? dayIdx.value : 0,
    subject: draft.subject,
    topic: draft.topic,
    goal: draft.goal,
    keyword: draft.keyword,
    minutes: draft.minutes,
  });
  draft.topic = '';
  draft.goal = '';
  draft.keyword = '';
}

const subjectDistribution = computed(() => {
  const subs = Array.from(new Set(dayTasks.value.map(t => t.subject)));
  return subs.map(sub => {
    const arr = dayTasks.value.filter(t => t.subject === sub);
    return { sub, arr, done: arr.filter(t => t.done).length, style: subjectsStore.getStyle(sub) };
  });
});

const weekBars = computed(() => {
  const labels = weekDays(store.weekStart);
  return labels.map((_, i) => {
    const dt = store.byDay[i] ?? [];
    return { dow: DOW[i], p: dt.length ? dt.filter(x => x.done).length / dt.length : 0 };
  });
});

onMounted(() => store.loadTasks());
</script>

<template>
  <div class="dand dand-shell with-sidebar" style="height:100vh;">
    <AppTopBar active="Task" />
    <AppSideNav active="오늘의 Task" />
    <main style="display:flex;flex-direction:column;min-width:0;background:var(--bg-soft);overflow:auto;">
      <!-- Hero -->
      <div style="padding:28px 40px 20px;background:var(--surface);border-bottom:1px solid var(--border);">
        <div style="display:flex;align-items:flex-end;gap:24px;">
          <div style="flex:1;">
            <div v-if="todayDow" style="font-size:12px;font-weight:600;color:var(--dand-blue);letter-spacing:0.04em;">오늘 · {{ todayDow }}요일</div>
            <div v-else style="font-size:12px;font-weight:600;color:var(--text-muted);letter-spacing:0.04em;">이번 주가 아닌 날짜입니다</div>
            <h1 style="font-size:32px;font-weight:800;letter-spacing:-0.03em;margin:4px 0 8px;">{{ todayDate }}</h1>
            <div style="display:flex;align-items:center;gap:16px;color:var(--text-3);font-size:13px;">
              <span v-if="dday" style="display:flex;align-items:center;gap:6px;"><AppIcon name="flag" :size="14" /> {{ examName }}까지 {{ dday }}</span>
              <span style="display:flex;align-items:center;gap:6px;"><AppIcon name="flame" :size="14" color="var(--dand-red)" /> 오늘 {{ dayTasks.length }}개 예정</span>
            </div>
          </div>
          <div style="display:flex;gap:24px;align-items:center;">
            <ProgressRing :value="pct" :size="92" :stroke="10" :color="pct >= 70 ? 'var(--dand-green)' : 'var(--dand-blue)'" label="완료율" />
            <div style="display:flex;flex-direction:column;gap:8px;">
              <div style="display:flex;align-items:center;gap:10px;">
                <div style="width:28px;height:28px;border-radius:8px;background:var(--gray-100);display:grid;place-items:center;">
                  <AppIcon name="list" :size="14" color="var(--dand-blue)" />
                </div>
                <div>
                  <div style="font-size:11px;color:var(--text-muted);font-weight:600;">계획된 Task</div>
                  <div style="font-size:13px;font-weight:700;">{{ dayTasks.length }}개</div>
                </div>
              </div>
              <div style="display:flex;align-items:center;gap:10px;">
                <div style="width:28px;height:28px;border-radius:8px;background:var(--gray-100);display:grid;place-items:center;">
                  <AppIcon name="check" :size="14" color="var(--dand-green)" />
                </div>
                <div>
                  <div style="font-size:11px;color:var(--text-muted);font-weight:600;">완료</div>
                  <div style="font-size:13px;font-weight:700;">{{ done }}개</div>
                </div>
              </div>
              <div style="display:flex;align-items:center;gap:10px;">
                <div style="width:28px;height:28px;border-radius:8px;background:var(--gray-100);display:grid;place-items:center;">
                  <AppIcon name="clock" :size="14" color="var(--dand-yellow)" />
                </div>
                <div>
                  <div style="font-size:11px;color:var(--text-muted);font-weight:600;">학습 시간</div>
                  <div style="font-size:13px;font-weight:700;">{{ Math.floor(doneMin/60) }}h {{ doneMin%60 }}m / {{ Math.floor(totalMin/60) }}h {{ totalMin%60 }}m</div>
                </div>
              </div>
            </div>
          </div>
        </div>
      </div>

      <div style="padding:24px 40px 40px;display:grid;grid-template-columns:1fr 380px;gap:24px;align-items:flex-start;">
        <!-- Task list -->
        <div style="display:flex;flex-direction:column;gap:12px;">
          <div style="display:flex;align-items:center;gap:12px;">
            <h2 style="font-size:18px;font-weight:700;margin:0;">오늘의 Task</h2>
            <span style="font-size:13px;color:var(--text-muted);">{{ done }}/{{ dayTasks.length }} 완료</span>
            <div style="margin-left:auto;display:flex;gap:6px;">
              <button class="dand-btn dand-btn-soft" style="height:32px;"><AppIcon name="filter" :size="14" /> 필터</button>
              <button class="dand-btn dand-btn-soft" style="height:32px;"><AppIcon name="sort" :size="14" /> 정렬</button>
            </div>
          </div>

          <TaskCard
            v-for="t in dayTasks"
            :key="t.id"
            :task="t"
            @toggle="store.toggle"
            @remove="store.removeTask"
          />

          <!-- Add task form -->
          <div class="dand-card" style="border-style:dashed;border-color:var(--border-strong);">
            <div style="padding:16px;display:flex;flex-direction:column;gap:12px;">
              <div style="display:flex;align-items:center;gap:8px;">
                <AppIcon name="plus" :size="16" color="var(--dand-blue)" />
                <span style="font-weight:700;font-size:14px;">Task 추가하기</span>
              </div>
              <div style="display:grid;grid-template-columns:160px 1fr;gap:8px;">
                <label style="display:flex;flex-direction:column;gap:4px;">
                  <span style="font-size:11px;color:var(--text-muted);font-weight:600;">구분</span>
                  <select v-model="draft.subject" style="height:36px;padding:0 12px;border-radius:8px;border:1px solid var(--border-strong);font-size:13px;outline:none;background:#fff;color:var(--text);">
                    <option v-for="s in subjectsStore.names" :key="s">{{ s }}</option>
                  </select>
                </label>
                <label style="display:flex;flex-direction:column;gap:4px;">
                  <span style="font-size:11px;color:var(--text-muted);font-weight:600;">주제</span>
                  <input v-model="draft.topic" placeholder="예: 의사표시의 하자" style="height:36px;padding:0 12px;border-radius:8px;border:1px solid var(--border-strong);font-size:13px;outline:none;background:#fff;color:var(--text);" />
                </label>
              </div>
              <label style="display:flex;flex-direction:column;gap:4px;">
                <span style="font-size:11px;color:var(--text-muted);font-weight:600;">학습 목표</span>
                <input v-model="draft.goal" placeholder="예: 착오·사기·강박 비교표 작성" style="height:36px;padding:0 12px;border-radius:8px;border:1px solid var(--border-strong);font-size:13px;outline:none;background:#fff;color:var(--text);" />
              </label>
              <label style="display:flex;flex-direction:column;gap:4px;">
                <span style="font-size:11px;color:var(--text-muted);font-weight:600;">Keyword</span>
                <input v-model="draft.keyword" placeholder="쉼표로 구분 · 예: 동기의 착오, 제3자 보호" style="height:36px;padding:0 12px;border-radius:8px;border:1px solid var(--border-strong);font-size:13px;outline:none;background:#fff;color:var(--text);" />
              </label>
              <div style="display:flex;align-items:center;gap:10px;margin-top:4px;">
                <div style="display:flex;gap:6px;">
                  <button
                    v-for="m in [30, 45, 60, 90, 120]"
                    :key="m"
                    :style="{
                      height:'28px', padding:'0 10px', borderRadius:'999px',
                      border: draft.minutes === m ? '1.5px solid var(--dand-blue)' : '1px solid var(--border-strong)',
                      background: draft.minutes === m ? 'var(--dand-blue-50)' : '#fff',
                      color: draft.minutes === m ? 'var(--dand-blue)' : 'var(--text-2)',
                      fontSize:'12px', fontWeight:'600', cursor:'pointer',
                    }"
                    @click="draft.minutes = m"
                  >{{ m }}분</button>
                </div>
                <button class="dand-btn dand-btn-primary" style="margin-left:auto;" @click="addTask">추가</button>
              </div>
            </div>
          </div>
        </div>

        <!-- Right rail -->
        <div style="display:flex;flex-direction:column;gap:16px;position:sticky;top:16px;">
          <!-- Subject distribution -->
          <div class="dand-card" style="padding:18px;">
            <div style="font-size:11px;font-weight:700;color:var(--text-muted);text-transform:uppercase;letter-spacing:0.06em;">과목별 분포</div>
            <div style="display:flex;flex-direction:column;gap:10px;margin-top:12px;">
              <div v-for="{ sub, arr, done: d, style: s } in subjectDistribution" :key="sub" style="display:flex;align-items:center;gap:10px;">
                <span :style="{ width:'10px', height:'10px', borderRadius:'3px', background: s.color, flexShrink:'0' }"></span>
                <div style="flex:1;font-size:13px;font-weight:600;">{{ sub }}</div>
                <div style="font-size:12px;color:var(--text-3);">{{ d }}/{{ arr.length }}</div>
                <div style="width:60px;height:6px;border-radius:99px;background:var(--gray-200);overflow:hidden;">
                  <div :style="{ width: `${arr.length ? d/arr.length*100 : 0}%`, height:'100%', background: s.color }"></div>
                </div>
              </div>
            </div>
          </div>

          <!-- Weekly mini bar chart -->
          <div class="dand-card" style="padding:18px;">
            <div style="font-size:11px;font-weight:700;color:var(--text-muted);text-transform:uppercase;letter-spacing:0.06em;">이번 주 흐름</div>
            <div style="display:flex;align-items:flex-end;gap:6px;margin-top:14px;height:64px;">
              <div v-for="(b, i) in weekBars" :key="i" style="flex:1;display:flex;flex-direction:column;align-items:center;gap:4px;">
                <div style="width:100%;flex:1;display:flex;align-items:flex-end;">
                  <div :style="{
                    width:'100%',
                    height: `${Math.max(b.p * 100, 8)}%`,
                    background: i === store.todayIdx ? 'var(--dand-blue)' : (b.p === 1 ? 'var(--dand-green)' : 'var(--gray-300)'),
                    borderRadius:'4px',
                  }"></div>
                </div>
                <div :style="{ fontSize:'10px', color: i === store.todayIdx ? 'var(--dand-blue)' : 'var(--text-muted)', fontWeight:'700' }">{{ b.dow }}</div>
              </div>
            </div>
          </div>

          <button class="dand-btn dand-btn-soft" style="align-self:stretch;background:var(--dand-blue-50);color:var(--dand-blue);">
            <AppIcon name="sparkle" :size="14" color="var(--dand-blue)" /> AI로 오늘 일정 다시 짜기
          </button>
        </div>
      </div>
    </main>
  </div>
</template>
