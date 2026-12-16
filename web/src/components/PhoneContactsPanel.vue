<script setup lang="ts">
import { onMounted, ref } from 'vue'
import { Person24Regular } from '@vicons/fluent'
import PhoneContactsDrawer from './PhoneContactsDrawer.vue'
import { usePhoneIdentity } from '../composables/usePhoneIdentity'
import { useContactImport } from '../composables/useContactImport'
import { t } from '../i18n'

const emit = defineEmits<{
  dial: [number: string]
}>()
const props = defineProps<{ deviceId?: string }>()

const identities = usePhoneIdentity()
const drawerOpen = ref(false)
const {
  importing,
  dropActive,
  onDragEnter,
  onDragOver,
  onDragLeave,
  onDrop
} = useContactImport({
  deviceId: () => props.deviceId,
  reloadContacts: identities.reloadContacts,
  onComplete: () => { drawerOpen.value = true }
})

onMounted(() => {
  void identities.ensureContacts().catch(() => {})
})

</script>

<template>
  <section
    class="contacts-bar"
    :class="{ 'is-drop': dropActive, 'is-busy': importing }"
    aria-labelledby="phone-contacts-title"
    @dragenter="onDragEnter"
    @dragover="onDragOver"
    @dragleave="onDragLeave"
    @drop="onDrop"
  >
    <h2 id="phone-contacts-title">
      {{ t('calls.contacts.title') }} <span>{{ identities.contactsTotal }}</span>
    </h2>
    <button type="button" class="contacts-open" aria-describedby="phone-contacts-title" @click="drawerOpen = true">
      <el-icon aria-hidden="true"><Person24Regular /></el-icon>
      {{ dropActive ? t('calls.contacts.dropToImport') : (importing ? t('calls.contacts.importing') : t('calls.contacts.viewAll')) }}
    </button>
    <PhoneContactsDrawer v-model="drawerOpen" :device-id="props.deviceId" kind="dial" @select="emit('dial', $event)" />
  </section>
</template>

<style scoped>
.contacts-bar {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 4px 12px;
  padding-block: 4px 10px;
  border-bottom: 1px solid var(--ui-border);
}
.contacts-bar.is-drop { outline: 1px dashed var(--ui-text); outline-offset: 4px; }
.contacts-bar h2 { margin: 0; color: var(--ui-text); font-size: var(--ui-font-title); }
.contacts-bar h2 span { margin-inline-start: 3px; color: var(--ui-text-muted); font-size: var(--ui-font-caption); }
.contacts-open {
  min-height: 44px;
  padding-inline: 10px;
  display: inline-flex;
  align-items: center;
  gap: 6px;
  border: 0;
  border-radius: var(--ui-radius-sm);
  background: none;
  color: var(--ui-text);
  cursor: pointer;
}
.contacts-open:hover { background: var(--ui-surface-muted); }
.contacts-open:focus-visible { outline: 2px solid var(--ui-primary); outline-offset: 2px; }
</style>
