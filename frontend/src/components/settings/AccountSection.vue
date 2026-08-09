<script setup lang="ts">
import { useAuthStore } from '@/stores/auth';

const auth = useAuthStore();
</script>

<template>
  <section class="settings-section dand-card">
    <h2 class="section-heading">계정 정보</h2>
    <div class="profile-row">
      <span class="profile-label">이메일</span>
      <span class="profile-value">{{ auth.user?.email }}</span>
    </div>
  </section>
</template>
