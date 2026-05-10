<script setup lang="ts">
import { ref } from 'vue';
import * as api from '@/services/wails';

const currentPassword = ref('');
const newPassword = ref('');
const confirmNewPassword = ref('');
const saved = ref(false);
const error = ref('');
const saving = ref(false);

async function changePassword() {
  error.value = '';
  saved.value = false;
  if (newPassword.value !== confirmNewPassword.value) {
    error.value = '새 비밀번호가 일치하지 않습니다';
    return;
  }
  saving.value = true;
  try {
    await api.changePassword(currentPassword.value, newPassword.value);
    currentPassword.value = '';
    newPassword.value = '';
    confirmNewPassword.value = '';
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
    <h2 class="section-heading">비밀번호 변경</h2>
    <form class="settings-form" @submit.prevent="changePassword">
      <div class="field-group">
        <label class="field-label">현재 비밀번호</label>
        <input v-model="currentPassword" type="password" class="field-input" placeholder="현재 비밀번호" autocomplete="current-password" required />
      </div>
      <div class="field-group">
        <label class="field-label">새 비밀번호 (10자 이상, 문자와 숫자 포함)</label>
        <input v-model="newPassword" type="password" class="field-input" placeholder="새 비밀번호" autocomplete="new-password" required />
      </div>
      <div class="field-group">
        <label class="field-label">새 비밀번호 확인</label>
        <input v-model="confirmNewPassword" type="password" class="field-input" placeholder="새 비밀번호 재입력" autocomplete="new-password" required />
      </div>
      <p v-if="error" class="form-error">{{ error }}</p>
      <div class="form-footer">
        <span v-if="saved" class="form-success">변경되었습니다</span>
        <button type="submit" class="dand-btn dand-btn-primary" :disabled="saving">
          {{ saving ? '변경 중...' : '비밀번호 변경' }}
        </button>
      </div>
    </form>
  </section>
</template>
