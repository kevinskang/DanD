<script setup lang="ts">
import { computed } from 'vue';

interface DataPoint {
  label: string;
  value: number;
  planned?: number;
}

const props = withDefaults(defineProps<{
  data: DataPoint[];
  height?: number;
  colorByIndex?: (i: number) => string;
}>(), {
  height: 220,
});

const max = computed(() => Math.max(...props.data.map(d => d.planned ?? d.value)));
</script>

<template>
  <div :style="{ position:'relative', width:'100%', height:`${height}px`, display:'flex', alignItems:'flex-end', gap:'12px', padding:'12px 0 28px' }">
    <!-- Y-axis grid -->
    <div style="position:absolute;inset:12px 0 28px 0;display:flex;flex-direction:column;justify-content:space-between;pointer-events:none;">
      <div v-for="v in [100,75,50,25,0]" :key="v" style="border-top:1px dashed var(--border);position:relative;">
        <span style="position:absolute;left:-2px;top:-7px;font-size:10px;color:var(--text-muted);background:#fff;padding:0 4px;">{{ v }}%</span>
      </div>
    </div>
    <!-- Bars -->
    <div
      v-for="(d, i) in data"
      :key="i"
      style="flex:1;display:flex;flex-direction:column;align-items:center;gap:6px;position:relative;height:100%;"
    >
      <div style="flex:1;width:100%;display:flex;align-items:flex-end;justify-content:center;position:relative;">
        <!-- Planned bar (background) -->
        <div style="width:70%;height:100%;background:var(--gray-100);border-radius:6px 6px 0 0;position:absolute;bottom:0;"></div>
        <!-- Done bar -->
        <div :style="{
          width:'70%',
          height:`${Math.min((d.value / (d.planned ?? max)) * 100, 100)}%`,
          background: colorByIndex ? colorByIndex(i) : ((d.value / (d.planned ?? max)) >= 1 ? 'var(--dand-green)' : 'var(--dand-blue)'),
          borderRadius:'6px 6px 0 0', position:'absolute', bottom:'0',
          transition:'height .6s',
        }"></div>
        <!-- Value label -->
        <div :style="{
          position:'absolute',
          bottom:`calc(${Math.min((d.value / (d.planned ?? max)) * 100, 100)}% + 6px)`,
          fontSize:'11px', fontWeight:'700', color:'var(--text)',
        }">{{ Math.round((d.value / (d.planned ?? max)) * 100) }}%</div>
      </div>
      <div style="position:absolute;bottom:4px;font-size:11px;color:var(--text-3);font-weight:600;">{{ d.label }}</div>
    </div>
  </div>
</template>
