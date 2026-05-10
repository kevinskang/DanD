<script setup lang="ts">
import AppIcon from '@/components/shared/AppIcon.vue';

defineProps<{
  label: string;
  value: string | number;
  unit?: string;
  delta?: number;
  icon: InstanceType<typeof AppIcon>['$props']['name'];
  color: string;
}>();
</script>

<template>
  <div class="dand-card" style="padding:20px;display:flex;flex-direction:column;gap:10px;">
    <div style="display:flex;align-items:center;gap:10px;">
      <div :style="{ width:'36px', height:'36px', borderRadius:'10px', background:`${color}1A`, display:'grid', placeItems:'center' }">
        <AppIcon :name="icon" :size="18" :color="color" />
      </div>
      <div style="font-size:12px;color:var(--text-3);font-weight:600;">{{ label }}</div>
    </div>
    <div style="display:flex;align-items:baseline;gap:6px;">
      <div style="font-size:30px;font-weight:800;letter-spacing:-0.03em;">{{ value }}</div>
      <div v-if="unit" style="font-size:13px;color:var(--text-muted);font-weight:600;">{{ unit }}</div>
    </div>
    <div v-if="delta !== undefined" :style="{ display:'flex', alignItems:'center', gap:'4px', fontSize:'12px', fontWeight:'700', color: delta >= 0 ? 'var(--dand-green)' : 'var(--dand-red)' }">
      <AppIcon :name="delta >= 0 ? 'arrow-up' : 'arrow-down'" :size="12" :color="delta >= 0 ? 'var(--dand-green)' : 'var(--dand-red)'" />
      {{ Math.abs(delta) }}% <span style="color:var(--text-muted);font-weight:500;">지난 주 대비</span>
    </div>
  </div>
</template>
