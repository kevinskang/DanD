<script setup lang="ts">
import { useAuthStore } from '@/stores/auth';

const auth = useAuthStore();
</script>

<template>
  <section class="settings-section dand-card">
    <h2 class="section-heading">계정 정보</h2>
    <div class="profile-row">
      <span class="profile-label">이름</span>
      <span class="profile-value">{{ auth.user?.name }}</span>
    </div>
    <div class="profile-row">
      <span class="profile-label">이메일</span>
      <span class="profile-value">{{ auth.user?.email }}</span>
    </div>
    <div class="profile-row">
      <span class="profile-label">역할</span>
      <span class="profile-value">{{ auth.user?.role === 'admin' ? '관리자' : '수험생' }}</span>
    </div>
  </section>
</template>
