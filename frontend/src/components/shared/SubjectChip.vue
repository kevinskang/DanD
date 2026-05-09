<script setup lang="ts">
import { computed } from 'vue';
import { useSubjectsStore } from '@/stores/subjects';

const props = withDefaults(defineProps<{
  name: string;
  size?: 'sm' | 'md';
}>(), {
  size: 'md',
});

const subjectsStore = useSubjectsStore();
const style = computed(() => subjectsStore.getStyle(props.name));
const sizing = computed(() => props.size === 'sm'
  ? { padding: '2px 8px', fontSize: '11px' }
  : { padding: '4px 10px', fontSize: '12px' },
);
</script>

<template>
  <span :style="{
    display: 'inline-flex',
    alignItems: 'center',
    gap: '6px',
    borderRadius: '999px',
    fontWeight: '600',
    color: style.color,
    background: style.bg,
    ...sizing,
  }">
    <span :style="{ width: '6px', height: '6px', borderRadius: '50%', background: style.color, flexShrink: '0' }"></span>
    {{ name }}
  </span>
</template>
