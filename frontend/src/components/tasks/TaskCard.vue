<script setup lang="ts">
import AppIcon from '@/components/shared/AppIcon.vue';
import SubjectChip from '@/components/shared/SubjectChip.vue';
import { computed } from 'vue';
import type { Task } from '@/types/task';
import { useSubjectsStore } from '@/stores/subjects';

const props = defineProps<{ task: Task }>();
const emit = defineEmits<{
  toggle: [id: string];
  remove: [id: string];
}>();

const subjectsStore = useSubjectsStore();
const style = computed(() => subjectsStore.getStyle(props.task.subject));
const keywords = computed(() => props.task.keyword.split(',').map(k => k.trim()));
</script>

<template>
  <div class="dand-card" :style="{
    padding: '16px',
    display: 'flex',
    alignItems: 'flex-start',
    gap: '14px',
    background: task.done ? 'var(--gray-50)' : 'var(--surface)',
    borderLeft: `4px solid ${style.color}`,
  }">
    <button
      :style="{
        width:'22px', height:'22px', borderRadius:'6px', marginTop:'1px', flexShrink:'0',
        border: task.done ? 'none' : `1.5px solid ${style.color}`,
        background: task.done ? style.color : 'transparent',
        display:'grid', placeItems:'center', cursor:'pointer',
      }"
      @click="emit('toggle', task.id)"
    >
      <AppIcon v-if="task.done" name="check" :size="14" color="#fff" />
    </button>

    <div style="flex:1;min-width:0;">
      <div style="display:flex;align-items:center;gap:8px;margin-bottom:4px;">
        <SubjectChip :name="task.subject" size="sm" />
        <span style="font-size:11px;color:var(--text-muted);font-weight:600;display:flex;align-items:center;gap:3px;">
          <AppIcon name="clock" :size="11" /> {{ task.minutes }}분
        </span>
        <span v-if="task.done" class="dand-chip" style="background:var(--dand-green-50);color:#1E7E3E;font-size:11px;">
          <AppIcon name="check" :size="10" color="#1E7E3E" /> 완료
        </span>
      </div>
      <div :style="{ fontSize:'15px', fontWeight:'700', color:'var(--text)', textDecoration: task.done ? 'line-through' : 'none', marginBottom:'4px' }">{{ task.topic }}</div>
      <div style="font-size:13px;color:var(--text-2);margin-bottom:8px;">{{ task.goal }}</div>
      <div style="display:flex;flex-wrap:wrap;gap:6px;">
        <span v-for="k in keywords" :key="k" style="font-size:11px;color:var(--text-3);background:var(--gray-100);padding:3px 8px;border-radius:4px;font-weight:500;">#{{ k }}</span>
      </div>
    </div>

    <div style="display:flex;gap:2px;">
      <button class="dand-iconbtn"><AppIcon name="edit" :size="15" /></button>
      <button class="dand-iconbtn" @click="emit('remove', task.id)"><AppIcon name="trash" :size="15" /></button>
    </div>
  </div>
</template>
