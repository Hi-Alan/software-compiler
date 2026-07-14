<script setup lang="ts">
import { computed } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { menus } from '@/config/menu'

const route = useRoute()
const router = useRouter()
const active = computed(() => route.path)

function onChange(value: string) {
  router.push(value)
}
</script>

<template>
  <t-layout style="min-height: 100vh">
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
        <router-view />
      </t-content>
    </t-layout>
  </t-layout>
</template>
