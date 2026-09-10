<script setup lang="ts">
import { ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { MessagePlugin } from 'tdesign-vue-next'
import { useI18n } from 'vue-i18n'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const { t } = useI18n()
const auth = useAuthStore()

const email = ref('')
const password = ref('')
const submitting = ref(false)

async function onSubmit() {
  submitting.value = true
  try {
    await auth.login(email.value, password.value)
    const redirect = typeof route.query.redirect === 'string' ? route.query.redirect : '/'
    await router.replace(redirect)
  } catch {
    MessagePlugin.error(t('auth.failed'))
  } finally {
    submitting.value = false
  }
}
</script>

<template>
  <div style="min-height:100vh;display:flex;align-items:center;justify-content:center;background:var(--td-bg-color-page, #f5f5f5)">
    <t-card style="width:360px" :title="t('auth.login')">
      <t-form label-align="top" @submit.prevent="onSubmit">
        <t-form-item :label="t('auth.email')">
          <t-input v-model="email" type="email" autocomplete="username" />
        </t-form-item>
        <t-form-item :label="t('auth.password')">
          <t-input v-model="password" type="password" autocomplete="current-password" />
        </t-form-item>
        <t-button theme="primary" type="submit" block :loading="submitting" style="margin-top:8px">
          {{ t('auth.submit') }}
        </t-button>
      </t-form>
    </t-card>
  </div>
</template>
