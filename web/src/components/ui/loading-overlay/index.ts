// Replaces the v-loading directive. The overlay is absolutely positioned, so the parent needs
// `relative` (and usually a min height):
//   <div class="relative min-h-24"><LoadingOverlay :show="loading" />...</div>
export { default as LoadingOverlay } from './LoadingOverlay.vue'
