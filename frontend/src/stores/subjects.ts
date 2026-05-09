import { defineStore } from 'pinia';
import { ref, computed } from 'vue';

const STORAGE_KEY = 'dand-subjects';

export interface SubjectDef {
  name: string;
  color: string;
}

export const COLOR_PALETTE = [
  '#1A73E8', // blue
  '#34A853', // green
  '#EA4335', // red
  '#B77900', // amber
  '#9334E6', // purple
  '#C2185B', // pink
  '#00ACC1', // cyan
  '#FF7043', // orange
  '#5C6BC0', // indigo
  '#5F6368', // gray
];

export const DEFAULT_SUBJECTS: SubjectDef[] = [
  { name: '헌법',       color: '#1A73E8' },
  { name: '민법',       color: '#34A853' },
  { name: '형법',       color: '#EA4335' },
  { name: '상법',       color: '#B77900' },
  { name: '민사소송법', color: '#9334E6' },
  { name: '형사소송법', color: '#C2185B' },
  { name: '행정법',     color: '#00ACC1' },
  { name: '주간 모의고사', color: '#1A73E8' },
  { name: '복습',       color: '#5F6368' },
  { name: '선택과목',   color: '#5F6368' },
];

function hexToRgba(hex: string, alpha: number): string {
  const r = parseInt(hex.slice(1, 3), 16);
  const g = parseInt(hex.slice(3, 5), 16);
  const b = parseInt(hex.slice(5, 7), 16);
  return `rgba(${r},${g},${b},${alpha})`;
}

export const useSubjectsStore = defineStore('subjects', () => {
  function load(): SubjectDef[] {
    try {
      const stored = localStorage.getItem(STORAGE_KEY);
      if (stored) return JSON.parse(stored) as SubjectDef[];
    } catch { /* ignore */ }
    return DEFAULT_SUBJECTS.map(s => ({ ...s }));
  }

  const subjects = ref<SubjectDef[]>(load());
  const names = computed(() => subjects.value.map(s => s.name));

  function persist() {
    localStorage.setItem(STORAGE_KEY, JSON.stringify(subjects.value));
  }

  function getStyle(name: string) {
    const s = subjects.value.find(x => x.name === name);
    const color = s?.color ?? '#5F6368';
    return { color, bg: hexToRgba(color, 0.12) };
  }

  function addSubject(name: string, color: string): boolean {
    const trimmed = name.trim();
    if (!trimmed || subjects.value.some(s => s.name === trimmed)) return false;
    subjects.value.push({ name: trimmed, color });
    persist();
    return true;
  }

  function removeSubject(name: string) {
    subjects.value = subjects.value.filter(s => s.name !== name);
    persist();
  }

  function updateColor(name: string, color: string) {
    const s = subjects.value.find(x => x.name === name);
    if (s) { s.color = color; persist(); }
  }

  function reset() {
    subjects.value = DEFAULT_SUBJECTS.map(s => ({ ...s }));
    persist();
  }

  return { subjects, names, getStyle, addSubject, removeSubject, updateColor, reset };
});
