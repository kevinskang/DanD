<script setup lang="ts">
import { useRouter } from 'vue-router';
import AppIcon from '@/components/shared/AppIcon.vue';
import AccountSection from '@/components/settings/AccountSection.vue';
import ExamSettingsForm from '@/components/settings/ExamSettingsForm.vue';
import SubjectSettings from '@/components/settings/SubjectSettings.vue';
import PasswordForm from '@/components/settings/PasswordForm.vue';

const router = useRouter();
</script>

<template>
  <div class="settings-shell dand-shell">
    <div class="settings-content">
      <div class="settings-header">
        <button class="back-btn" @click="router.back()">
          <AppIcon name="chevron-left" :size="18" />
          이전
        </button>
        <h1 class="settings-title">설정</h1>
      </div>

      <AccountSection />
      <ExamSettingsForm />
      <SubjectSettings />
      <PasswordForm />
    </div>
  </div>
</template>

<style>
.settings-shell {
  min-height: 100vh;
  padding: 32px 24px;
}

.settings-content {
  max-width: 520px;
  margin: 0 auto;
  display: flex;
  flex-direction: column;
  gap: 20px;
}

/* ── Header ── */
.settings-header {
  display: flex;
  align-items: center;
  gap: 12px;
}

.back-btn {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 6px 14px 6px 10px;
  border: 1.5px solid var(--outline-variant);
  border-radius: 999px;
  background: var(--surface);
  color: var(--on-surface-variant);
  font-size: 13px;
  font-weight: 500;
  font-family: inherit;
  cursor: pointer;
  transition: background 0.15s, color 0.15s;
}

.back-btn:hover {
  background: var(--surface-container-low);
  color: var(--on-surface);
}

.settings-title {
  font-size: 22px;
  font-weight: 700;
  color: var(--on-surface);
  margin: 0;
}

/* ── Section ── */
.settings-section { padding: 24px; }

.section-heading-row {
  display: flex;
  align-items: center;
  justify-content: space-between;
  margin-bottom: 16px;
}

.section-heading {
  font-size: 15px;
  font-weight: 600;
  color: var(--on-surface);
  margin: 0;
}

.reset-btn {
  font-size: 11px;
  color: var(--on-surface-variant);
  background: none;
  border: 1px solid var(--outline-variant);
  border-radius: 6px;
  padding: 4px 10px;
  cursor: pointer;
  font-family: inherit;
  transition: color 0.15s;
}

.reset-btn:hover { color: var(--on-surface); }

/* ── Subject list ── */
.subject-list {
  list-style: none;
  margin: 0 0 16px;
  padding: 0;
  display: flex;
  flex-direction: column;
  gap: 2px;
}

.subject-row {
  display: flex;
  align-items: center;
  gap: 10px;
  padding: 8px 4px;
  border-radius: 8px;
  transition: background 0.1s;
}

.subject-row:hover { background: var(--surface-container-low); }

.color-dot-wrap {
  position: relative;
  cursor: pointer;
}

.color-dot {
  display: block;
  width: 18px;
  height: 18px;
  border-radius: 50%;
  flex-shrink: 0;
  box-shadow: 0 0 0 2px rgba(0,0,0,0.08);
  transition: transform 0.15s;
}

.color-dot-wrap:hover .color-dot { transform: scale(1.15); }

.color-popover {
  position: absolute;
  top: 26px;
  left: 0;
  z-index: 10;
  background: var(--surface);
  border: 1px solid var(--outline-variant);
  border-radius: 10px;
  padding: 8px;
  display: none;
  grid-template-columns: repeat(5, 20px);
  gap: 6px;
  box-shadow: 0 4px 16px rgba(0,0,0,0.12);
}

.color-dot-wrap:hover .color-popover,
.color-dot-wrap:focus-within .color-popover {
  display: grid;
}

.palette-swatch {
  width: 20px;
  height: 20px;
  border-radius: 50%;
  border: 2px solid transparent;
  cursor: pointer;
  transition: transform 0.1s;
  padding: 0;
}

.palette-swatch:hover { transform: scale(1.2); }
.palette-swatch.active { border-color: var(--on-surface); }

.subject-name {
  flex: 1;
  font-size: 14px;
  font-weight: 500;
  color: var(--on-surface);
}

.delete-btn {
  background: none;
  border: none;
  padding: 4px;
  cursor: pointer;
  color: var(--on-surface-variant);
  border-radius: 6px;
  display: grid;
  place-items: center;
  opacity: 0;
  transition: opacity 0.1s, color 0.1s;
}

.subject-row:hover .delete-btn { opacity: 1; }
.delete-btn:hover { color: var(--error, #ba1a1a); }

.delete-confirm-text {
  font-size: 12px;
  color: var(--error, #ba1a1a);
  font-weight: 500;
}

.confirm-yes {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 6px;
  border: none;
  background: var(--error, #ba1a1a);
  color: #fff;
  cursor: pointer;
  font-family: inherit;
  font-weight: 600;
}

.confirm-no {
  font-size: 12px;
  padding: 3px 10px;
  border-radius: 6px;
  border: 1px solid var(--outline-variant);
  background: var(--surface);
  color: var(--on-surface-variant);
  cursor: pointer;
  font-family: inherit;
}

/* ── Add form ── */
.add-subject-form {
  border-top: 1px solid var(--outline-variant);
  padding-top: 16px;
  display: flex;
  flex-direction: column;
  gap: 10px;
}

.add-form-row {
  display: flex;
  align-items: center;
  gap: 10px;
}

.palette-row {
  display: flex;
  gap: 5px;
  flex-shrink: 0;
}

.add-input {
  flex: 1;
  padding: 8px 12px;
  font-size: 13px;
}

.add-btn {
  flex-shrink: 0;
  padding: 8px 16px;
  font-size: 13px;
}

.preview-chip {
  display: inline-flex;
  align-items: center;
  gap: 6px;
  padding: 4px 12px 4px 8px;
  border-radius: 999px;
  border: 1px solid;
  font-size: 13px;
  font-weight: 600;
  align-self: flex-start;
}

.preview-dot {
  width: 8px;
  height: 8px;
  border-radius: 50%;
  flex-shrink: 0;
}

/* ── Profile / Form ── */
.profile-row {
  display: flex;
  align-items: center;
  gap: 12px;
  padding: 8px 0;
  border-bottom: 1px solid var(--outline-variant);
}

.profile-row:last-child { border-bottom: none; }

.profile-label {
  font-size: 13px;
  color: var(--on-surface-variant);
  width: 60px;
  flex-shrink: 0;
}

.profile-value {
  font-size: 14px;
  color: var(--on-surface);
  font-weight: 500;
}

.settings-form {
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

.field-input:focus { border-color: var(--primary); }

.form-error {
  font-size: 13px;
  color: var(--error, #ba1a1a);
  margin: 0;
}

.form-success {
  font-size: 13px;
  color: #386a20;
  font-weight: 500;
}

.form-footer {
  display: flex;
  align-items: center;
  justify-content: flex-end;
  gap: 12px;
}
</style>
