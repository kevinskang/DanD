<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { useAuthStore } from '@/stores/auth';
import * as api from '@/services/wails';

const auth = useAuthStore();
const examName = ref('');
const examDate = ref('');
const saved = ref(false);
const error = ref('');
const saving = ref(false);

onMounted(async () => {
  try {
    const settings = await api.getSettings();
    examName.value = settings.examName;
    examDate.value = settings.examDate;
  } catch {
    // Settings remain editable from blank defaults if loading fails.
  }
});

async function save() {
  error.value = '';
  saved.value = false;
  saving.value = true;
  try {
    await api.saveSettings(examName.value, examDate.value);
    auth.updateUser({ examName: examName.value, examDate: examDate.value });
    saved.value = true;
    setTimeout(() => (saved.value = false), 2000);
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : String(e);
  } finally {
    saving.value = false;
  }
}
</script>

<template>
  <section class="settings-section dand-card">
    <h2 class="section-heading">시험 정보</h2>
    <form class="settings-form" @submit.prevent="save">
      <div class="field-group">
        <label class="field-label">준비 중인 시험</label>
        <input v-model="examName" type="text" class="field-input" placeholder="예: 사법시험, 공무원시험" />
      </div>
      <div class="field-group">
        <label class="field-label">시험 날짜</label>
        <input v-model="examDate" type="date" class="field-input" />
      </div>
      <p v-if="error" class="form-error">{{ error }}</p>
      <div class="form-footer">
        <span v-if="saved" class="form-success">저장되었습니다</span>
        <button type="submit" class="dand-btn dand-btn-primary" :disabled="saving">
          {{ saving ? '저장 중...' : '저장' }}
        </button>
      </div>
    </form>
  </section>
</template>
