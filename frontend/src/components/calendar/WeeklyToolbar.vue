<script setup lang="ts">
import { computed } from 'vue';
import { useRouter } from 'vue-router';
import AppIcon from '@/components/shared/AppIcon.vue';
import { useTasksStore } from '@/stores/tasks';
import { currentWeekStart, weekLabel } from '@/utils/week';

const emit = defineEmits<{ 'update:view': [v: string] }>();
const props = withDefaults(defineProps<{ view?: string }>(), { view: 'week' });
const router = useRouter();
const store = useTasksStore();

const label = computed(() => weekLabel(store.weekStart));
const doneCount = computed(() => store.tasks.filter(t => t.done).length);
const pendingCount = computed(() => store.tasks.filter(t => !t.done && t.day <= store.todayIdx).length);
const scheduledCount = computed(() => store.tasks.filter(t => !t.done && t.day > store.todayIdx).length);

async function goToToday() {
  await store.setWeek(currentWeekStart());
}
</script>

<template>
  <div style="display:flex;align-items:center;gap:12px;padding:14px 32px;border-bottom:1px solid var(--border);background:var(--surface);">
    <button class="dand-btn dand-btn-soft" style="height:34px;padding:0 14px;" @click="goToToday">오늘</button>
    <div style="display:flex;gap:2px;">
      <button class="dand-iconbtn" @click="store.goToPrevWeek()"><AppIcon name="chevron-left" :size="18" /></button>
      <button class="dand-iconbtn" @click="store.goToNextWeek()"><AppIcon name="chevron-right" :size="18" /></button>
    </div>
    <div style="font-size:18px;font-weight:700;letter-spacing:-0.02em;">{{ label }}</div>
    <div style="margin-left:auto;display:flex;align-items:center;gap:12px;">
      <div style="display:flex;align-items:center;gap:8px;">
        <div class="dand-chip" style="background:var(--dand-green-50);color:#1E7E3E;">
          <span style="width:6px;height:6px;background:var(--dand-green);border-radius:50%;"></span>
          완료 {{ doneCount }}
        </div>
        <div class="dand-chip" style="background:var(--dand-yellow-50);color:#9A6E00;">
          <span style="width:6px;height:6px;background:var(--dand-yellow);border-radius:50%;"></span>
          진행중 {{ pendingCount }}
        </div>
        <div class="dand-chip">
          <span style="width:6px;height:6px;background:var(--gray-400);border-radius:50%;"></span>
          예정 {{ scheduledCount }}
        </div>
      </div>
      <div style="display:flex;background:var(--gray-100);border-radius:999px;padding:3px;">
        <button
          v-for="v in [['주간','week'],['일간','day'],['월간','month']]"
          :key="v[0]"
          :style="{
            height:'28px',padding:'0 14px',border:'0',borderRadius:'999px',cursor:'pointer',
            background: props.view === v[1] ? '#fff' : 'transparent',
            color: props.view === v[1] ? 'var(--dand-blue)' : 'var(--text-3)',
            fontWeight:'600',fontSize:'13px',
            boxShadow: props.view === v[1] ? 'var(--sh-1)' : 'none',
          }"
          @click="emit('update:view', v[1])"
        >{{ v[0] }}</button>
      </div>
      <button class="dand-btn dand-btn-primary" @click="router.push('/today')">
        <AppIcon name="plus" :size="16" color="#fff" /> Task 추가
      </button>
    </div>
  </div>
</template>
