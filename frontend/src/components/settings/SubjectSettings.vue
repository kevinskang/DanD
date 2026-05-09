<script setup lang="ts">
import { ref } from 'vue';
import AppIcon from '@/components/shared/AppIcon.vue';
import { useSubjectsStore, COLOR_PALETTE } from '@/stores/subjects';

const subjectsStore = useSubjectsStore();
const newSubjectName = ref('');
const newSubjectColor = ref(COLOR_PALETTE[0]);
const error = ref('');
const deleteConfirm = ref<string | null>(null);

function addSubject() {
  error.value = '';
  const ok = subjectsStore.addSubject(newSubjectName.value, newSubjectColor.value);
  if (!ok) {
    error.value = '이미 존재하거나 이름이 비어 있습니다';
    return;
  }
  newSubjectName.value = '';
  newSubjectColor.value = COLOR_PALETTE[0];
}

function removeSubject(name: string) {
  subjectsStore.removeSubject(name);
  deleteConfirm.value = null;
}
</script>

<template>
  <section class="settings-section dand-card">
    <div class="section-heading-row">
      <h2 class="section-heading">학습 구분 관리</h2>
      <button class="reset-btn" @click="subjectsStore.reset()">기본값으로 초기화</button>
    </div>

    <ul class="subject-list">
      <li v-for="subject in subjectsStore.subjects" :key="subject.name" class="subject-row">
        <div class="color-dot-wrap">
          <span class="color-dot" :style="{ background: subject.color }"></span>
          <div class="color-popover">
            <button
              v-for="color in COLOR_PALETTE"
              :key="color"
              class="palette-swatch"
              :class="{ active: subject.color === color }"
              :style="{ background: color }"
              @click="subjectsStore.updateColor(subject.name, color)"
            />
          </div>
        </div>

        <span class="subject-name">{{ subject.name }}</span>

        <template v-if="deleteConfirm === subject.name">
          <span class="delete-confirm-text">삭제할까요?</span>
          <button class="confirm-yes" @click="removeSubject(subject.name)">삭제</button>
          <button class="confirm-no" @click="deleteConfirm = null">취소</button>
        </template>
        <button v-else class="delete-btn" @click="deleteConfirm = subject.name">
          <AppIcon name="trash" :size="14" />
        </button>
      </li>
    </ul>

    <div class="add-subject-form">
      <div class="add-form-row">
        <div class="palette-row">
          <button
            v-for="color in COLOR_PALETTE"
            :key="color"
            class="palette-swatch"
            :class="{ active: newSubjectColor === color }"
            :style="{ background: color }"
            @click="newSubjectColor = color"
          />
        </div>
        <input
          v-model="newSubjectName"
          type="text"
          class="field-input add-input"
          placeholder="새 구분 이름"
          @keydown.enter.prevent="addSubject"
        />
        <button class="dand-btn dand-btn-primary add-btn" @click="addSubject">추가</button>
      </div>
      <div class="preview-chip" :style="{ background: `${newSubjectColor}1f`, color: newSubjectColor, borderColor: `${newSubjectColor}40` }">
        <span class="preview-dot" :style="{ background: newSubjectColor }"></span>
        {{ newSubjectName || '구분명 미리보기' }}
      </div>
      <p v-if="error" class="form-error">{{ error }}</p>
    </div>
  </section>
</template>
