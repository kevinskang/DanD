<script setup lang="ts">
import { computed } from 'vue';

interface DataPoint {
  label: string;
  value: number;
}

const props = withDefaults(defineProps<{
  data: DataPoint[];
  height?: number;
}>(), {
  height: 200,
});

const W = 600;
const H = computed(() => props.height - 30);
const maxVal = computed(() => Math.max(...props.data.map(d => d.value)) * 1.1);
const stepX = computed(() => W / (props.data.length - 1));

const pts = computed(() =>
  props.data.map((d, i) => [i * stepX.value, H.value - (d.value / maxVal.value) * H.value]),
);

const path = computed(() =>
  pts.value.map((p, i) => (i === 0 ? `M ${p[0]} ${p[1]}` : `L ${p[0]} ${p[1]}`)).join(' '),
);

const area = computed(() =>
  `${path.value} L ${W} ${H.value} L 0 ${H.value} Z`,
);
</script>

<template>
  <div :style="{ width:'100%', height:`${height}px` }">
    <svg :viewBox="`0 0 ${W} ${height}`" width="100%" :height="height" preserveAspectRatio="none">
      <defs>
        <linearGradient id="lc-grad" x1="0" y1="0" x2="0" y2="1">
          <stop offset="0%" stop-color="var(--dand-blue)" stop-opacity="0.18"/>
          <stop offset="100%" stop-color="var(--dand-blue)" stop-opacity="0"/>
        </linearGradient>
      </defs>
      <line v-for="t in [0, 0.25, 0.5, 0.75, 1]" :key="t" x1="0" :x2="W" :y1="H * t" :y2="H * t" stroke="var(--border)" stroke-dasharray="3 4"/>
      <path :d="area" fill="url(#lc-grad)"/>
      <path :d="path" fill="none" stroke="var(--dand-blue)" stroke-width="2.5" stroke-linejoin="round" stroke-linecap="round"/>
      <g v-for="(p, i) in pts" :key="i">
        <circle :cx="p[0]" :cy="p[1]" r="4" fill="#fff" stroke="var(--dand-blue)" stroke-width="2"/>
        <text :x="p[0]" :y="height - 8" text-anchor="middle" font-size="11" fill="#5F6368" font-weight="600">{{ data[i].label }}</text>
      </g>
    </svg>
  </div>
</template>
