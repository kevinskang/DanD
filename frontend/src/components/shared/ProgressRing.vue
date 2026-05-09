<script setup lang="ts">
import { computed } from 'vue';

const props = withDefaults(defineProps<{
  value?: number;
  size?: number;
  stroke?: number;
  color?: string;
  track?: string;
  label?: string;
}>(), {
  value: 78,
  size: 72,
  stroke: 8,
  color: 'var(--dand-blue)',
  track: 'var(--gray-200)',
});

const r = computed(() => (props.size - props.stroke) / 2);
const circumference = computed(() => 2 * Math.PI * r.value);
const offset = computed(() => circumference.value * (1 - props.value / 100));
</script>

<template>
  <div :style="{ position: 'relative', width: `${size}px`, height: `${size}px` }">
    <svg :width="size" :height="size" :style="{ transform: 'rotate(-90deg)' }">
      <circle
        :cx="size / 2" :cy="size / 2" :r="r"
        :stroke="track" :stroke-width="stroke" fill="none"
      />
      <circle
        :cx="size / 2" :cy="size / 2" :r="r"
        :stroke="color" :stroke-width="stroke"
        stroke-linecap="round" fill="none"
        :stroke-dasharray="circumference"
        :stroke-dashoffset="offset"
        style="transition: stroke-dashoffset 0.6s"
      />
    </svg>
    <div :style="{
      position: 'absolute', inset: '0', display: 'grid', placeItems: 'center',
      textAlign: 'center', lineHeight: '1.05',
    }">
      <div>
        <div :style="{ fontSize: `${size * 0.27}px`, fontWeight: '800', letterSpacing: '-0.02em' }">
          {{ value }}<span :style="{ fontSize: `${size * 0.16}px`, fontWeight: '600', color: 'var(--text-3)' }">%</span>
        </div>
        <div v-if="label" :style="{ fontSize: '10px', color: 'var(--text-muted)', fontWeight: '600' }">{{ label }}</div>
      </div>
    </div>
  </div>
</template>
