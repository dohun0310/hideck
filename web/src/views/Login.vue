<script setup lang="ts">
import { nextTick, ref } from 'vue'
import { useAuthStore } from '../stores/auth'
import { useRoute, useRouter } from 'vue-router'
import { systemService } from '../services/system'
import { t } from '../i18n'
import type { PasswordCredentialStatus } from '../types/credentials'
import { Button } from '../components/ui/button'
import { Dialog, DialogContent, DialogHeader, DialogTitle } from '../components/ui/dialog'
import { PasswordInput } from '../components/ui/input-group'
import { message } from '../components/ui/message'
import { MessageBox } from '../components/ui/message-box'

const auth = useAuthStore()
const router = useRouter()
const route = useRoute()
const form = ref({ username: '', password: '', totpCode: '' })
const totpRequired = ref(false)
const totpInput = ref<HTMLInputElement | null>(null)
const loading = ref(false)
const passwordChangeOpen = ref(false)
const changingPassword = ref(false)
const passwordChangeError = ref('')
const newPasswordInput = ref<{ focus: () => void } | null>(null)
const passwordChangeForm = ref({ old_password: '', new_password: '', confirm_password: '' })

async function handleLogin() {
  if (!form.value.username || !form.value.password) {
    message.warning(t('login.needCredentials'))
    return
  }

  if (totpRequired.value && !/^\d{6}$/.test(form.value.totpCode)) {
    message.warning(t('login.needTotp'))
    return
  }

  loading.value = true
  const result = await auth.login(form.value.username, form.value.password, totpRequired.value ? form.value.totpCode : '')
  loading.value = false
  if (!result.ok) {
    if (result.code === 'totp_required') {
      totpRequired.value = true
      await nextTick()
      totpInput.value?.focus()
      return
    }
    form.value.totpCode = ''
    message.error(result.code === 'invalid_totp' ? t('login.invalidTotp') : t('login.failed'))
    return
  }

  if (await startPasswordRemediation(result.credential)) {
    return
  }
  await completeLogin(t('login.welcome'))
}

async function startPasswordRemediation(status: PasswordCredentialStatus): Promise<boolean> {
  if (!status.change_required) return false
  if (status.management === 'environment') {
    const variable = status.environment_variable || 'PROXY_WEB_PASSWORD'
    await MessageBox.alert(
      t('login.weakPasswordEnv', { variable }),
      t('login.weakPasswordTitle'),
      { confirmButtonText: t('login.weakPasswordAck'), showClose: false, closeOnClickModal: false, closeOnPressEscape: false, type: 'warning' }
    )
    return false
  }
  passwordChangeForm.value = {
    old_password: form.value.password,
    new_password: '',
    confirm_password: ''
  }
  form.value.password = ''
  passwordChangeError.value = ''
  passwordChangeOpen.value = true
  return true
}

async function submitPasswordChange() {
  passwordChangeError.value = validatePasswordChange()
  if (passwordChangeError.value) return

  changingPassword.value = true
  const result = await systemService.changePassword(passwordChangeForm.value)
  changingPassword.value = false
  if (!result.ok) {
    passwordChangeError.value = result.error.message || t('appUi.loginUpdateFailed')
    return
  }
  auth.applyToken(result.data.token)
  await completeLogin(t('login.passwordUpdated'))
}

function validatePasswordChange(): string {
  if (!passwordChangeForm.value.old_password || !passwordChangeForm.value.new_password) {
    return t('appUi.loginBothPasswords')
  }
  if (passwordChangeForm.value.new_password !== passwordChangeForm.value.confirm_password) {
    return t('appUi.loginMismatch')
  }
  return ''
}

async function completeLogin(successMessage: string) {
  passwordChangeOpen.value = false
  passwordChangeForm.value = { old_password: '', new_password: '', confirm_password: '' }
  passwordChangeError.value = ''
  form.value.password = ''
  message.success(successMessage)
  await redirectAfterLogin()
}

async function redirectAfterLogin() {
  const queryRedirect = typeof route.query.redirect === 'string' ? route.query.redirect : ''
  let redirect = queryRedirect ? decodeURIComponent(queryRedirect) : ''
  if (!redirect) {
    try {
      redirect = sessionStorage.getItem('post_login_redirect') || ''
    } catch {
      // Storage can be unavailable in hardened browser contexts.
    }
  }
  if (redirect) {
    try {
      sessionStorage.removeItem('post_login_redirect')
    } catch {
      // Storage can be unavailable in hardened browser contexts.
    }
    await router.push(redirect)
    return
  }
  await router.push('/')
}
</script>

<template>
  <main class="login-page">
    <header class="login-heading">
      <h1>{{ t('login.title') }}</h1>
      <p>{{ t('login.subtitle') }}</p>
    </header>

    <form class="login-form" :aria-busy="loading" @submit.prevent="handleLogin">
      <div class="login-field">
        <label for="login-username">{{ t('login.username') }}</label>
        <input
          id="login-username"
          v-model.trim="form.username"
          type="text"
          name="username"
          autocomplete="username"
          :placeholder="t('login.usernamePlaceholder')"
        />
      </div>
      <div class="login-field">
        <label for="login-password">{{ t('login.password') }}</label>
        <input
          id="login-password"
          v-model="form.password"
          type="password"
          name="password"
          autocomplete="current-password"
          :placeholder="t('login.passwordPlaceholder')"
        />
      </div>
      <div v-if="totpRequired" class="login-field">
        <label for="login-totp">{{ t('login.totp') }}</label>
        <input
          id="login-totp"
          ref="totpInput"
          v-model.trim="form.totpCode"
          type="text"
          name="totp"
          inputmode="numeric"
          autocomplete="one-time-code"
          pattern="[0-9]{6}"
          maxlength="6"
          :placeholder="t('login.totpPlaceholder')"
        />
      </div>
      <button class="login-submit" type="submit" :disabled="loading">
        {{ loading ? t('login.verifying') : t('login.submit') }}
      </button>
    </form>

    <Dialog v-model:open="passwordChangeOpen">
      <DialogContent
        class="sm:max-w-[440px]"
        :show-close-button="false"
        :close-on-click-outside="false"
        :close-on-escape="false"
        @opened="newPasswordInput?.focus()"
      >
        <DialogHeader>
          <DialogTitle>{{ t('login.changePassword') }}</DialogTitle>
        </DialogHeader>
      <form class="password-change-form" @submit.prevent="submitPasswordChange">
        <p class="password-change-notice">{{ t('appUi.loginWeakNotice') }}</p>

        <div class="space-y-1">
          <label for="login-current-password">{{ t('appUi.loginCurrentPassword') }}</label>
          <PasswordInput
            id="login-current-password"
            v-model="passwordChangeForm.old_password"
            autocomplete="current-password"
          />
        </div>
        <div class="space-y-1">
          <label for="login-new-password">{{ t('appUi.loginNewPassword') }}</label>
          <PasswordInput
            id="login-new-password"
            ref="newPasswordInput"
            v-model="passwordChangeForm.new_password"
            autocomplete="new-password"
            :placeholder="t('appUi.loginPasswordLength')"
          />
        </div>
        <div class="space-y-1">
          <label for="login-confirm-password">{{ t('appUi.loginConfirmPassword') }}</label>
          <PasswordInput
            id="login-confirm-password"
            v-model="passwordChangeForm.confirm_password"
            autocomplete="new-password"
          />
        </div>

        <p v-if="passwordChangeError" class="password-change-error" role="alert">
          {{ passwordChangeError }}
        </p>
        <div class="password-change-actions">
          <Button variant="outline" class="h-11" :disabled="changingPassword" @click="completeLogin(t('login.welcome'))">
            {{ t('appUi.loginLater') }}
          </Button>
          <Button type="submit" class="h-11" :loading="changingPassword">
            {{ t('appUi.loginUpdateAndContinue') }}
          </Button>
        </div>
      </form>
      </DialogContent>
    </Dialog>
  </main>
</template>

<style scoped>
.login-page {
  width: min(100%, 360px);
  background: var(--ui-bg);
}

.login-heading { padding-bottom: 20px; border-bottom: 1px solid var(--ui-border); }
.login-heading h1 { font-size: var(--ui-font-page-title); font-weight: 750; line-height: 1.25; }
.login-heading p { margin-top: 6px; color: var(--ui-text-muted); }
.login-form { display: grid; gap: 16px; margin-top: 20px; }
.login-field { display: grid; gap: 5px; }
label { color: var(--ui-text); font-size: var(--ui-font-body-sm); font-weight: 650; }

.login-field input {
  width: 100%;
  min-width: 0;
  min-height: 44px;
  padding: 8px 11px;
  border: 1px solid var(--ui-control-border);
  border-radius: var(--ui-radius-input);
  background: var(--ui-bg);
  color: var(--ui-text);
  font-size: 16px;
}

.login-field input::placeholder { color: var(--ui-text-muted); }
.login-field input:focus { border-color: var(--ui-accent); outline: 2px solid var(--ui-accent); outline-offset: 1px; }

.login-submit {
  min-height: 44px;
  margin-top: 4px;
  padding: 8px 12px;
  border-radius: var(--ui-radius-md);
  background: var(--ui-primary-solid);
  color: var(--ui-on-primary);
  font-weight: 700;
  cursor: pointer;
}

.login-submit:hover:not(:disabled) { background: var(--ui-primary-hover); }
.login-submit:disabled { cursor: wait; }
.password-change-form { display: grid; gap: 14px; }
.password-change-notice, .password-change-error { margin: 0; font-size: var(--ui-font-body-sm); }
.password-change-notice { color: var(--ui-text-muted); }
.password-change-error { color: var(--ui-danger); }
.password-change-actions { display: flex; flex-wrap: wrap; justify-content: flex-end; gap: 8px; }
</style>
