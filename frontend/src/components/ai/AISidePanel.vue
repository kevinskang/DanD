<script setup lang="ts">
import { ref } from 'vue';
import AppIcon from '@/components/shared/AppIcon.vue';
import SubjectChip from '@/components/shared/SubjectChip.vue';
import { useTasksStore } from '@/stores/tasks';
import { useUIStore } from '@/stores/ui';
import type { AISuggestion } from '@/types/task';
import { AI_SUGGESTIONS } from '@/data/mock';

const store = useTasksStore();
const ui = useUIStore();
const suggestions = ref<AISuggestion[]>(AI_SUGGESTIONS);

async function addTask(s: AISuggestion) {
  await store.addTask({
    weekStart: store.weekStart,
    day: store.todayIdx >= 0 ? store.todayIdx : 0,
    subject: s.subject === '학습 자료' ? '복습' : s.subject,
    topic: s.topic,
    goal: s.reason,
    keyword: s.keyword,
    minutes: s.minutes,
  });
}
</script>

<template>
  <div style="width:360px;flex:0 0 360px;border-left:1px solid var(--border);background:var(--surface);display:flex;flex-direction:column;min-height:0;">
    <!-- Header -->
    <div style="padding:16px 20px;display:flex;align-items:center;gap:10px;border-bottom:1px solid var(--border);">
      <div style="width:32px;height:32px;border-radius:10px;display:grid;place-items:center;background:linear-gradient(135deg,var(--dand-blue),var(--dand-purple));">
        <AppIcon name="sparkle" :size="16" color="#fff" />
      </div>
      <div style="flex:1;">
        <div style="font-size:14px;font-weight:700;">AI 학습 추천</div>
        <div style="font-size:11px;color:var(--text-muted);">오늘의 키워드 기반 · {{ suggestions.length }}개</div>
      </div>
      <button class="dand-iconbtn" @click="ui.toggleAIPanel()"><AppIcon name="close" :size="16" /></button>
    </div>

    <!-- Keywords -->
    <div style="padding:12px 20px;border-bottom:1px solid var(--border);">
      <div style="font-size:11px;font-weight:600;color:var(--text-muted);text-transform:uppercase;letter-spacing:0.06em;margin-bottom:6px;">학습 키워드 분석</div>
      <div style="display:flex;flex-wrap:wrap;gap:6px;">
        <span v-for="k in ['죄수론','담보물권','행정행위','상상적경합','저당권']" :key="k"
          class="dand-chip" style="background:var(--dand-blue-50);color:var(--dand-blue);">#{{ k }}</span>
      </div>
    </div>

    <!-- Suggestions -->
    <div style="flex:1;overflow:auto;padding:12px 16px;display:flex;flex-direction:column;gap:10px;">
      <div v-for="s in suggestions" :key="s.id" class="dand-card" style="padding:14px;display:flex;flex-direction:column;gap:10px;">
        <div style="display:flex;align-items:flex-start;gap:8px;">
          <SubjectChip :name="s.subject" size="sm" />
          <div style="margin-left:auto;display:flex;align-items:center;gap:4px;font-size:11px;color:var(--text-3);font-weight:600;">
            <AppIcon name="sparkle" :size="11" color="var(--dand-purple)" />
            {{ s.confidence }}%
          </div>
        </div>
        <div style="font-size:14px;font-weight:700;line-height:1.35;color:var(--text);">{{ s.topic }}</div>
        <div style="font-size:12px;color:var(--text-3);line-height:1.5;padding:8px 10px;background:var(--dand-blue-50);border-radius:8px;display:flex;align-items:flex-start;gap:6px;">
          <AppIcon name="sparkle" :size="11" color="var(--dand-blue)" style="margin-top:2px;flex-shrink:0;" />
          {{ s.reason }}
        </div>
        <div style="display:flex;align-items:center;gap:6px;flex-wrap:wrap;">
          <span style="font-size:11px;color:var(--text-muted);font-weight:600;">키워드</span>
          <span v-for="k in s.keyword.split(',')" :key="k" style="font-size:11px;color:var(--text-2);font-weight:500;">#{{ k.trim() }}</span>
        </div>
        <div style="display:flex;flex-direction:column;gap:4px;font-size:11px;color:var(--text-3);">
          <div style="font-weight:600;color:var(--text-muted);">참고 자료</div>
          <div v-for="r in s.refs" :key="r" style="display:flex;align-items:center;gap:6px;">
            <AppIcon name="link" :size="11" color="var(--text-muted)" /> {{ r }}
          </div>
        </div>
        <div style="display:flex;gap:8px;margin-top:4px;">
          <button class="dand-btn dand-btn-soft" style="height:32px;padding:0 12px;font-size:12px;flex:1;">
            <AppIcon name="clock" :size="13" /> {{ s.minutes }}분
          </button>
          <button class="dand-btn dand-btn-primary" style="height:32px;padding:0 14px;font-size:12px;flex:1;" @click="addTask(s)">
            <AppIcon name="plus" :size="13" color="#fff" /> Task 추가
          </button>
        </div>
      </div>
    </div>

    <!-- Footer -->
    <div style="padding:16px;border-top:1px solid var(--border);background:var(--gray-50);">
      <div style="font-size:11px;color:var(--text-3);line-height:1.5;">
        DanD AI는 입력하신 주제·키워드를 기반으로 학습을 보조합니다.<br/>
        추천은 참고용이며, 실제 학습 계획에 반영 여부는 직접 결정해 주세요.
      </div>
    </div>
  </div>
</template>
