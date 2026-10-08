<script setup lang="ts">
import { computed, onMounted, onUnmounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { menus } from '@/config/menu'
import { useAuthStore } from '@/stores/auth'

const route = useRoute()
const router = useRouter()
const active = computed(() => route.path)
const requestError = ref('')
const isPublicPage = computed(() => route.meta.public === true)
const auth = useAuthStore()

async function onLogout() {
  await auth.logout()
  router.replace('/login')
}

function onChange(value: string) {
  router.push(value)
}

function onHttpError(event: Event) {
  requestError.value = String((event as CustomEvent).detail?.message ?? '请求失败')
}

onMounted(() => window.addEventListener('scc:http-error', onHttpError))
onUnmounted(() => window.removeEventListener('scc:http-error', onHttpError))
</script>

<template>
  <router-view v-if="isPublicPage" />
  <t-layout v-else style="min-height: 100vh">
    <t-aside width="220px" style="border-right: 1px solid var(--td-component-stroke)">
      <div style="padding: 16px 20px; font-weight: 600; font-size: 18px">CRM</div>
      <t-menu :value="active" @change="onChange">
        <t-menu-item v-for="m in menus" :key="m.path" :value="m.path">
          {{ m.title }}
        </t-menu-item>
      </t-menu>
    </t-aside>
    <t-layout>
      <t-content style="padding: 24px">
        <t-alert
          v-if="requestError"
          theme="error"
          :message="requestError"
          close
          style="margin-bottom: 16px"
          @close="requestError = ''"
        />
        <div style="display:flex;justify-content:flex-end;margin-bottom:8px">
          <t-button variant="text" @click="onLogout">退出</t-button>
        </div>
        <router-view />
      </t-content>
    </t-layout>
  </t-layout>
</template>
