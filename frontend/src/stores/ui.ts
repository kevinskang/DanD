import { defineStore } from 'pinia';

export const useUIStore = defineStore('ui', {
  state: () => ({
    aiPanelOpen: true,
  }),
  actions: {
    toggleAIPanel() {
      this.aiPanelOpen = !this.aiPanelOpen;
    },
  },
});
