<script setup lang="ts">
import ConfirmPopup from 'primevue/confirmpopup';
import Toast from 'primevue/toast';
import { computed } from 'vue';
import { useRoute } from 'vue-router';
import MainLayout from './layouts/MainLayout.vue';

const route = useRoute();

const layout = computed(() => {
  return route.meta.layout || MainLayout;
});

</script>

<template>
  <Toast />
  <ConfirmPopup />
  <ConfirmDialog group="dialog" />

  <component :is="layout">
    <RouterView />
  </component>
</template>