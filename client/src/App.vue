<script setup lang="ts">
import { mdiHome, mdiMonitor, mdiNote, mdiShield, mdiTimerSand } from '@mdi/js';
import DynamicDialog from 'primevue/dynamicdialog';
import Menu from 'primevue/menu';
import type { MenuItem } from 'primevue/menuitem';
import Toast from 'primevue/toast';
import { ref } from 'vue';
import { useRouter } from 'vue-router';
import MdIcon from './components/MdIcon.vue';

const router = useRouter();

const items = ref<MenuItem[]>([
  {
    label: 'Home',
    icon: mdiHome,
    route: "/"
  },
  {
    label: 'Deployments',
    icon: mdiMonitor,
    route: "/deployments"
  },
  {
    label: 'Templates',
    icon: mdiNote,
    route: "/templates"
  },
  {
    label: 'Administration',
    icon: mdiShield
  }
]);

</script>

<template>
  <Toast />

  <div class="flex items-start gap-8 m-4">
    <Menu :model="items" class="sidebar">
      <template #start>
        <div class="text-center my-5 flex items-center justify-center">
          <MdIcon :i="mdiTimerSand" size="30" />
          <RouterLink to="/" class="text-2xl wordmark">Quicksand</RouterLink>
        </div>
      </template>
      <template #item="{ item, props }">
        <RouterLink v-if="item.route" :to="item.route" class="p-menuitem-link gap-3">
          <MdIcon :i="item.icon" size="20" />
          <span class="menu-label">{{ item.label }}</span>
        </RouterLink>
        <a v-else :href="item.url" :target="item.target" v-bind="props.action" class="gap-3">
          <MdIcon :i="item.icon" size="20" />
          <span class="menu-label">{{ item.label }}</span>
        </a>
      </template>
    </Menu>

    <div class="content">
      <main>
        <RouterView />
        <DynamicDialog />
      </main>
    </div>
  </div>
</template>

<style>
.sidebar {
  min-width: 18rem;
  border-right: var(--sidebar-border);
  box-shadow: var(--sidebar-shadow);
  border: none;
}

.sidebar>.p-menu-list {
  overflow: auto;
}

.sidebar.p-menu .p-menuitem:not(.p-highlight):not(.p-disabled).p-focus>.p-menuitem-content {
  background: none;
}

.sidebar.p-menu .p-menuitem:not(.p-highlight):not(.p-disabled)>.p-menuitem-content:hover,
.sidebar.p-menu .p-menuitem:not(.p-highlight):not(.p-disabled)>.p-menuitem-content:has(a.router-link-active) {
  color: rgba(255, 255, 255, 0.87);
  background: rgba(255, 255, 255, 0.04);
}

.sidebar .p-menuitem-content {
  border-radius: 0.7rem;
  margin: 0.4rem 0.7rem;
}
</style>