<script setup lang="ts">
import MdIcon from "@/components/MdIcon.vue";
import { mdiChartLine } from "@mdi/js";
</script>

<template>
  <Card>
    <template #title>Welcome</template>
    <template #content>
      <p class="opacity-80">
        Welcome to the Quicksand admin dashboard. Manage templates, deployments, networks, and
        system configuration using the menu on the left.
      </p>
    </template>
  </Card>

  <Card>
    <template #title>Usage</template>
    <template #content>
      <div class="usage-placeholder">
        <MdIcon :i="mdiChartLine" size="2.5lh" />
        <span>Resource usage graphs (RAM, CPU, storage) are coming soon.</span>
      </div>
    </template>
  </Card>
</template>

<style scoped>
.usage-placeholder {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.75rem;
  padding: 3rem 1rem;
  border: 1px dashed var(--p-content-border-color);
  border-radius: 0.7rem;
  opacity: 0.55;
  text-align: center;
}
</style>
