<script lang="ts" setup>

import MdIcon from "@/components/MdIcon.vue";
import { useDeploymentsStore } from "@/stores/deployments.ts";
import { useTemplatesStore } from "@/stores/templates.ts";
import { mdiArrowRight, mdiMonitor, mdiNote, mdiSwapHorizontal } from "@mdi/js";
import { onMounted } from "vue";

const deployments = useDeploymentsStore();
const templates = useTemplatesStore();

onMounted(() => {
  deployments.update();
  templates.update();
});

</script>

<template>
  <div class="mb-10">
    <h1 class="text-4xl">Welcome to Quicksand</h1>
    <p class="opacity-60 mt-1">Deploy, analyze, and manage isolated virtual machines.</p>
  </div>

  <div class="stat-grid">
    <RouterLink to="/deployments">
      <Card class="stat-card">
        <template #content>
          <div class="stat-mark">
            <MdIcon :i="mdiMonitor" size="1.6lh" />
          </div>
          <div class="stat-value">{{ deployments.count }}</div>
          <div class="stat-label">Active Deployments</div>
          <div class="stat-sub">Running virtual machines</div>
        </template>
      </Card>
    </RouterLink>

    <RouterLink to="/templates">
      <Card class="stat-card">
        <template #content>
          <div class="stat-mark">
            <MdIcon :i="mdiNote" size="1.6lh" />
          </div>
          <div class="stat-value">{{ templates.count }}</div>
          <div class="stat-label">Templates</div>
          <div class="stat-sub">Available to deploy</div>
        </template>
      </Card>
    </RouterLink>
  </div>

  <h2 class="text-xl mb-4">Quick actions</h2>
  <div class="action-grid">
    <RouterLink class="action-card" to="/templates">
      <MdIcon :i="mdiNote" size="1.3lh" />
      <span class="grow">Deploy a template</span>
      <MdIcon :i="mdiArrowRight" size="1.1lh" />
    </RouterLink>
    <RouterLink class="action-card" to="/deployments">
      <MdIcon :i="mdiMonitor" size="1.3lh" />
      <span class="grow">View deployments</span>
      <MdIcon :i="mdiArrowRight" size="1.1lh" />
    </RouterLink>
    <RouterLink class="action-card" to="/files">
      <MdIcon :i="mdiSwapHorizontal" size="1.3lh" />
      <span class="grow">Transfer files</span>
      <MdIcon :i="mdiArrowRight" size="1.1lh" />
    </RouterLink>
  </div>
</template>

<style scoped>
.stat-grid {
  display: grid;
  gap: 1.25rem;
  grid-template-columns: repeat(auto-fit, minmax(15rem, 1fr));
  margin-bottom: 3rem;
}

.stat-grid a:hover {
  text-decoration: none;
}

.stat-card {
  margin-bottom: 0;
  transition: background-color 0.15s, border-color 0.15s;
}

.stat-grid a:hover .stat-card {
  background-color: var(--p-highlight-background);
  border-color: color-mix(in srgb, var(--p-primary-color), transparent 70%);
}

.stat-mark {
  display: inline-flex;
  align-items: center;
  justify-content: center;
  height: 2.8rem;
  width: 2.8rem;
  margin-bottom: 1rem;
  border-radius: 0.7rem;
  color: var(--p-primary-color);
  background-color: color-mix(in srgb, var(--p-primary-color), transparent 86%);
}

.stat-value {
  font-size: 2.5rem;
  font-weight: 700;
  line-height: 1;
}

.stat-label {
  margin-top: 0.4rem;
  font-weight: 600;
}

.stat-sub {
  font-size: 0.8rem;
  opacity: 0.55;
}

.action-grid {
  display: grid;
  gap: 0.75rem;
  grid-template-columns: repeat(auto-fit, minmax(16rem, 1fr));
}

.action-card {
  display: flex;
  align-items: center;
  gap: 0.85rem;
  padding: 0.9rem 1.1rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.7rem;
  transition: background-color 0.15s, border-color 0.15s;
}

.action-card:hover {
  text-decoration: none;
  background-color: var(--p-highlight-background);
  border-color: color-mix(in srgb, var(--p-primary-color), transparent 70%);
}

.action-card .mdicon:last-child {
  opacity: 0.4;
  transition: opacity 0.15s, transform 0.15s;
}

.action-card:hover .mdicon:last-child {
  opacity: 0.9;
  transform: translateX(2px);
}
</style>