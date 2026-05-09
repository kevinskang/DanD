<script setup lang="ts">
import { ref, computed, onMounted } from 'vue';
import AppTopBar from '@/components/shared/AppTopBar.vue';
import AppIcon from '@/components/shared/AppIcon.vue';
import StatCard from '@/components/dashboard/StatCard.vue';
import type { StudentSummary } from '@/types/task';
import { adminGetAllStudents } from '@/services/wails';
import { currentWeekStart, ddayLabel } from '@/utils/week';

const students = ref<StudentSummary[]>([]);
const loading = ref(true);

onMounted(async () => {
  try {
    students.value = await adminGetAllStudents(currentWeekStart());
  } finally {
    loading.value = false;
  }
});

const avgWeeklyRate = computed(() => {
  if (!students.value.length) return 0;
  return Math.round(students.value.reduce((s, x) => s + x.weeklyRate, 0) / students.value.length);
});

const lowPerformers = computed(() => students.value.filter(s => s.weeklyRate < 50).length);

const distribution = computed(() => {
  const buckets = [
    { range: '90~100%', count: 0, color: 'var(--dand-green)' },
    { range: '70~89%',  count: 0, color: 'var(--dand-blue)' },
    { range: '50~69%',  count: 0, color: 'var(--dand-yellow)' },
    { range: '0~49%',   count: 0, color: 'var(--dand-red)' },
  ];
  for (const s of students.value) {
    if (s.weeklyRate >= 90) buckets[0].count++;
    else if (s.weeklyRate >= 70) buckets[1].count++;
    else if (s.weeklyRate >= 50) buckets[2].count++;
    else buckets[3].count++;
  }
  return buckets;
});
const total = computed(() => students.value.length || 1);

const avatarColors = ['#1A73E8','#34A853','#FBBC04','#EA4335','#9334E6'];

const W = 600, H = 180;
const trendA = [{l:'13w',v:64},{l:'14w',v:68},{l:'15w',v:62},{l:'16w',v:71},{l:'17w',v:67},{l:'18w',v:avgWeeklyRate.value || 73}];
const trendB = [{l:'13w',v:58},{l:'14w',v:61},{l:'15w',v:65},{l:'16w',v:64},{l:'17w',v:69},{l:'18w',v:80}];
const stepX = W / (trendA.length - 1);
function toPath(data: {l:string;v:number}[]) {
  return data.map((d, i) => `${i === 0 ? 'M' : 'L'} ${i * stepX} ${H - (d.v / 100) * H}`).join(' ');
}
</script>

<template>
  <div class="dand dand-shell with-sidebar" style="height:100vh;">
    <AppTopBar active="관리자" />

    <!-- Custom admin side nav -->
    <aside class="dand-side">
      <div style="margin:4px 8px 12px;padding:14px;border-radius:12px;background:var(--gray-900);color:#fff;">
        <div style="font-size:11px;font-weight:600;letter-spacing:0.04em;opacity:0.7;">관리자 모드</div>
        <div style="font-size:18px;font-weight:700;margin-top:2px;">수험생 관리</div>
        <div style="font-size:12px;opacity:0.7;margin-top:2px;">전체 {{ students.length }}명</div>
      </div>
      <div class="dand-side-section">모니터링</div>
      <div class="dand-side-item active"><AppIcon name="chart" :size="18" /><span>전체 현황</span></div>
      <div class="dand-side-item"><AppIcon name="users" :size="18" /><span>수험생 목록</span></div>
      <div class="dand-side-section" style="margin-top:8px;">관리</div>
      <div class="dand-side-item"><AppIcon name="settings" :size="18" /><span>설정</span></div>
    </aside>

    <main style="display:flex;flex-direction:column;min-width:0;background:var(--bg-soft);overflow:auto;">
      <div style="padding:24px 32px;border-bottom:1px solid var(--border);background:var(--surface);">
        <h1 style="font-size:24px;font-weight:800;letter-spacing:-0.03em;margin:0;">전체 수험생 현황</h1>
      </div>

      <div v-if="loading" style="padding:60px;text-align:center;color:var(--text-muted);">로딩 중...</div>

      <div v-else style="padding:32px;display:flex;flex-direction:column;gap:20px;">
        <!-- Stat row -->
        <div style="display:grid;grid-template-columns:repeat(4,1fr);gap:16px;">
          <StatCard label="전체 수험생" :value="String(students.length)" unit="명" :delta="0" icon="users" color="#1A73E8" />
          <StatCard label="평균 주간 수행률" :value="String(avgWeeklyRate)" unit="%" :delta="0" icon="target" color="#34A853" />
          <StatCard label="저조 인원 (50% 미만)" :value="String(lowPerformers)" unit="명" :delta="0" icon="flag" color="#EA4335" />
          <StatCard label="등록 완료" :value="String(students.length)" unit="명" :delta="0" icon="check" color="#FBBC04" />
        </div>

        <div style="display:grid;grid-template-columns:1fr 1.6fr;gap:16px;align-items:flex-start;">
          <!-- Distribution -->
          <div class="dand-card" style="padding:24px;">
            <div style="font-size:16px;font-weight:700;">수행률 분포</div>
            <div style="font-size:12px;color:var(--text-3);margin-top:2px;">이번 주 기준 · {{ students.length }}명</div>
            <div style="display:flex;flex-direction:column;gap:10px;margin-top:18px;">
              <div v-for="d in distribution" :key="d.range" style="display:grid;grid-template-columns:90px 1fr 60px;gap:12px;align-items:center;">
                <div style="font-size:13px;font-weight:600;">{{ d.range }}</div>
                <div style="height:22px;background:var(--gray-100);border-radius:6px;overflow:hidden;">
                  <div :style="{
                    width:`${d.count/total*100}%`, height:'100%', background:d.color, borderRadius:'6px',
                    display:'flex', alignItems:'center', justifyContent:'flex-end', paddingRight:'8px',
                    fontSize:'11px', color:'#fff', fontWeight:'700',
                  }">{{ d.count > 0 ? d.count : '' }}</div>
                </div>
                <div style="font-size:12px;color:var(--text-3);text-align:right;">{{ Math.round(d.count/total*100) }}%</div>
              </div>
            </div>
          </div>

          <!-- Group trend (static for now) -->
          <div class="dand-card" style="padding:24px;">
            <div style="display:flex;align-items:center;justify-content:space-between;">
              <div>
                <div style="font-size:16px;font-weight:700;">그룹 평균 수행률 추이</div>
                <div style="font-size:12px;color:var(--text-3);margin-top:2px;">최근 6주</div>
              </div>
            </div>
            <div style="margin-top:14px;">
              <svg :viewBox="`0 0 ${W} ${H + 24}`" width="100%" :height="H + 24" preserveAspectRatio="none">
                <line v-for="t in [0,0.25,0.5,0.75,1]" :key="t" x1="0" :x2="W" :y1="H*t" :y2="H*t" stroke="var(--border)" stroke-dasharray="3 4"/>
                <path :d="toPath(trendA)" fill="none" stroke="var(--dand-blue)" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round"/>
                <path :d="toPath(trendB)" fill="none" stroke="var(--dand-green)" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round"/>
                <text v-for="(d,i) in trendA" :key="'l'+i" :x="i*stepX" :y="H+18" text-anchor="middle" font-size="11" fill="#5F6368" font-weight="600">{{ d.l }}</text>
              </svg>
            </div>
          </div>
        </div>

        <!-- Student table -->
        <div class="dand-card" style="overflow:hidden;">
          <div style="padding:18px 24px;display:flex;align-items:center;border-bottom:1px solid var(--border);">
            <div style="font-size:16px;font-weight:700;">수험생 학습 진척 현황</div>
            <span style="margin-left:12px;font-size:12px;color:var(--text-muted);">총 {{ students.length }}명</span>
          </div>
          <div v-if="!students.length" style="padding:40px;text-align:center;color:var(--text-muted);">등록된 수험생이 없습니다</div>
          <table v-else style="width:100%;border-collapse:collapse;">
            <thead>
              <tr style="background:var(--gray-50);border-bottom:1px solid var(--border);">
                <th v-for="h in ['이름','시험 / D-day','주간 수행률','전체 수행률','상세']" :key="h"
                  style="padding:10px 16px;font-size:11px;font-weight:700;color:var(--text-muted);text-transform:uppercase;letter-spacing:0.06em;text-align:left;">{{ h }}</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="(s, i) in students" :key="s.id" style="border-bottom:1px solid var(--border);">
                <td style="padding:14px 16px;">
                  <div style="display:flex;align-items:center;gap:10px;">
                    <div :style="{
                      width:'32px', height:'32px', borderRadius:'50%',
                      background: avatarColors[i % 5],
                      display:'grid', placeItems:'center', color:'#fff', fontWeight:'700', fontSize:'12px',
                    }">{{ s.name.slice(1,2) }}</div>
                    <div>
                      <div style="font-size:13px;font-weight:700;">{{ s.name }}</div>
                      <div style="font-size:11px;color:var(--text-muted);">{{ s.email }}</div>
                    </div>
                  </div>
                </td>
                <td style="padding:14px 16px;">
                  <div style="font-size:13px;font-weight:600;">{{ s.examName || '미설정' }}</div>
                  <div style="font-size:11px;color:var(--text-muted);">{{ s.examDate ? ddayLabel(s.examDate) : '-' }}</div>
                </td>
                <td style="padding:14px 16px;min-width:200px;">
                  <div style="display:flex;align-items:center;gap:10px;">
                    <div style="flex:1;height:8px;background:var(--gray-100);border-radius:999px;overflow:hidden;">
                      <div :style="{
                        width:`${s.weeklyRate}%`, height:'100%',
                        background: s.weeklyRate >= 80 ? 'var(--dand-green)' : (s.weeklyRate >= 60 ? 'var(--dand-blue)' : (s.weeklyRate >= 40 ? 'var(--dand-yellow)' : 'var(--dand-red)')),
                      }"></div>
                    </div>
                    <span style="font-size:13px;font-weight:700;min-width:36px;text-align:right;">{{ Math.round(s.weeklyRate) }}%</span>
                  </div>
                </td>
                <td style="padding:14px 16px;font-size:13px;font-weight:600;">{{ Math.round(s.totalRate) }}%</td>
                <td style="padding:14px 16px;">
                  <button class="dand-btn dand-btn-ghost" style="height:30px;padding:0 12px;font-size:12px;">보기</button>
                </td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </main>
  </div>
</template>
