<script setup lang="ts">
import { ref } from 'vue';
import { useRouter, useRoute } from 'vue-router';
import { useAuthStore } from '@/stores/auth';

const router = useRouter();
const route = useRoute();
const auth = useAuthStore();

const email = ref('');
const password = ref('');
const error = ref('');
const loading = ref(false);

async function submit() {
  error.value = '';
  loading.value = true;
  try {
    await auth.login(email.value, password.value);
    const redirect = (route.query.redirect as string) || '/calendar';
    router.push(redirect);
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
        <span class="auth-logo-sub">학습 관리 시스템</span>
      </div>

      <form class="auth-form" @submit.prevent="submit">
        <div class="field-group">
          <label class="field-label">이메일</label>
          <input
            v-model="email"
            type="email"
            class="field-input"
            placeholder="your@email.com"
            autocomplete="email"
            required
          />
        </div>

        <div class="field-group">
          <label class="field-label">비밀번호</label>
          <input
            v-model="password"
            type="password"
            class="field-input"
            placeholder="비밀번호 입력"
            autocomplete="current-password"
            required
          />
        </div>

        <p v-if="error" class="auth-error">{{ error }}</p>

        <button type="submit" class="dand-btn dand-btn-primary auth-submit" :disabled="loading">
          {{ loading ? '로그인 중...' : '로그인' }}
        </button>
      </form>

      <p class="auth-footer">
        계정이 없으신가요?
        <router-link to="/register" class="auth-link">회원가입</router-link>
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
}

.auth-card {
  width: 100%;
  max-width: 400px;
  padding: 40px 36px 32px;
}

.auth-logo {
  text-align: center;
  margin-bottom: 32px;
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
  gap: 16px;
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
