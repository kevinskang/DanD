<script setup lang="ts">
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

const router = useRouter();
const auth = useAuthStore();

const name = ref('');
const email = ref('');
const password = ref('');
const confirmPassword = ref('');
const examName = ref('');
const examDate = ref('');
const error = ref('');
const loading = ref(false);

async function submit() {
  error.value = '';
  if (password.value !== confirmPassword.value) {
    error.value = '비밀번호가 일치하지 않습니다';
    return;
  }
  loading.value = true;
  try {
    await auth.register(name.value, email.value, password.value);
    // Save exam info if provided
    if (examName.value || examDate.value) {
      const { saveSettings } = await import('@/services/wails');
      await saveSettings(examName.value, examDate.value);
      auth.updateUser({ examName: examName.value, examDate: examDate.value });
    }
    router.push('/calendar');
  } catch (e: unknown) {
    error.value = e instanceof Error ? e.message : String(e);
  } finally {
    loading.value = false;
  }
}
</script>

<template>
  <div class="auth-shell">
    <div class="auth-card dand-card">
      <div class="auth-logo">
        <span class="auth-logo-text">DanD</span>
        <span class="auth-logo-sub">계정 만들기</span>
      </div>

      <form class="auth-form" @submit.prevent="submit">
        <div class="field-group">
          <label class="field-label">이름</label>
          <input v-model="name" type="text" class="field-input" placeholder="홍길동" required />
        </div>

        <div class="field-group">
          <label class="field-label">이메일</label>
          <input v-model="email" type="email" class="field-input" placeholder="your@email.com" autocomplete="email" required />
        </div>

        <div class="field-group">
          <label class="field-label">비밀번호 (10자 이상, 문자와 숫자 포함)</label>
          <input v-model="password" type="password" class="field-input" placeholder="비밀번호 입력" autocomplete="new-password" required />
        </div>

        <div class="field-group">
          <label class="field-label">비밀번호 확인</label>
          <input v-model="confirmPassword" type="password" class="field-input" placeholder="비밀번호 재입력" autocomplete="new-password" required />
        </div>

        <div class="section-divider">
          <span>시험 정보 (선택)</span>
        </div>

        <div class="field-group">
          <label class="field-label">준비 중인 시험</label>
          <input v-model="examName" type="text" class="field-input" placeholder="예: 사법시험, 공무원시험" />
        </div>

        <div class="field-group">
          <label class="field-label">시험 날짜</label>
          <input v-model="examDate" type="date" class="field-input" />
        </div>

        <p v-if="error" class="auth-error">{{ error }}</p>

        <button type="submit" class="dand-btn dand-btn-primary auth-submit" :disabled="loading">
          {{ loading ? '가입 중...' : '회원가입' }}
        </button>
      </form>

      <p class="auth-footer">
        이미 계정이 있으신가요?
        <router-link to="/login" class="auth-link">로그인</router-link>
      </p>
    </div>
  </div>
</template>

<style scoped>
.auth-shell {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: var(--surface-container-low);
  padding: 24px 0;
}

.auth-card {
  width: 100%;
  max-width: 400px;
  padding: 40px 36px 32px;
}

.auth-logo {
  text-align: center;
  margin-bottom: 28px;
}

.auth-logo-text {
  display: block;
  font-size: 32px;
  font-weight: 700;
  color: var(--primary);
  letter-spacing: -1px;
}

.auth-logo-sub {
  font-size: 13px;
  color: var(--on-surface-variant);
  margin-top: 4px;
  display: block;
}

.auth-form {
  display: flex;
  flex-direction: column;
  gap: 14px;
}

.field-group {
  display: flex;
  flex-direction: column;
  gap: 6px;
}

.field-label {
  font-size: 13px;
  font-weight: 500;
  color: var(--on-surface-variant);
}

.field-input {
  border: 1.5px solid var(--outline-variant);
  border-radius: 10px;
  padding: 10px 14px;
  font-size: 14px;
  font-family: inherit;
  background: var(--surface);
  color: var(--on-surface);
  outline: none;
  transition: border-color 0.15s;
}

.field-input:focus {
  border-color: var(--primary);
}

.section-divider {
  display: flex;
  align-items: center;
  gap: 10px;
  margin: 4px 0 2px;
  font-size: 12px;
  color: var(--on-surface-variant);
  font-weight: 500;
}

.section-divider::before,
.section-divider::after {
  content: '';
  flex: 1;
  height: 1px;
  background: var(--outline-variant);
}

.auth-error {
  font-size: 13px;
  color: var(--error, #ba1a1a);
  margin: 0;
  text-align: center;
}

.auth-submit {
  width: 100%;
  padding: 12px;
  font-size: 15px;
  margin-top: 4px;
}

.auth-footer {
  text-align: center;
  font-size: 13px;
  color: var(--on-surface-variant);
  margin: 20px 0 0;
}

.auth-link {
  color: var(--primary);
  text-decoration: none;
  font-weight: 500;
}

.auth-link:hover {
  text-decoration: underline;
}
</style>
