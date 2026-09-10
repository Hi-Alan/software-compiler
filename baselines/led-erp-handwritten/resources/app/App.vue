<template>
    <router-view />
</template>

<script>
import { defineComponent } from 'vue';

/**
 * Track A root component (realsee shape: defineComponent + setup()).
 * Layout & auth-aware shell composition land together with the auth store
 * and router guards in M1-3 skeleton; entity pages are M1-4.
 */
export default defineComponent({
    name: 'App',
});
</script>
