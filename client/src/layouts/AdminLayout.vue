<script lang="ts" setup>

import MdIcon from "@/components/MdIcon.vue";
import PageHeader from "@/components/PageHeader.vue";
import {
  mdiAccountMultiple,
  mdiBackupRestore,
  mdiBellAlert,
  mdiChartDonut,
  mdiCogs,
  mdiHome,
  mdiLock,
  mdiMonitor,
  mdiNetwork,
  mdiNote,
  mdiTextBoxEditOutline
} from "@mdi/js";
import Menu from "primevue/menu";
import type { MenuItem } from "primevue/menuitem";
import { computed, ref } from "vue";
import { RouterLink, useRoute } from "vue-router";
import MainLayout from "./MainLayout.vue";

const route = useRoute();

const items = ref<MenuItem[]>([
  {
    label: "Dashboard",
    route: "/admin",
    icon: mdiHome
  },
  {
    label: "Virtual Machines",
    items: [
      {
        label: "Templates",
        route: "/admin/templates",
        icon: mdiNote
      },
      {
        label: "Deployments",
        route: "/admin/deployments",
        icon: mdiMonitor
      },
      {
        label: "Networks",
        route: "/admin/networks",
        icon: mdiNetwork
      },
      {
        label: "Agent",
        route: "/admin/agent",
        icon: mdiCogs
      }
    ]
  },
  {
    label: "Accounts",
    items: [
      {
        label: "Users",
        route: "/admin/users",
        icon: mdiAccountMultiple
      },
      {
        label: "Quotas",
        route: "/admin/quotas",
        icon: mdiChartDonut
      },
      {
        label: "Authentication",
        route: "/admin/authentication",
        icon: mdiLock
      }
    ]
  },
  {
    label: "Configuration",
    items: [
      {
        label: "Backup & Restore",
        route: "/admin/backup",
        icon: mdiBackupRestore
      }
    ]
  },
  {
    label: "Monitoring",
    items: [
      {
        label: "Events",
        route: "/admin/events",
        icon: mdiBellAlert
      },
      {
        label: "Logs",
        route: "/admin/logs",
        icon: mdiTextBoxEditOutline
      }
    ]
  }

]);

const pageTitle = computed(() => {
  if (route.meta.title && route.meta.title !== "admin") {
    return `Administration: ${String(route.meta.title)}`;
  }
  return "Administration";
});
</script>

<template>
  <MainLayout>
    <PageHeader :back-link="$route.meta.backLink as string || ''" :title="pageTitle" />

    <div class="flex gap-8 items-start md:flex-row flex-col">
      <Menu :model="items" class="admin-menu">
        <template #item="{ item }">
          <RouterLink :to="item.route" class="p-menu-item-link gap-2">
            <MdIcon v-if="item.icon" :i="item.icon" size="20" />
            {{ item.label }}
          </RouterLink>
        </template>
      </Menu>

      <div class="admin-content flex-grow">
        <slot></slot>
      </div>

    </div>
  </MainLayout>
</template>

<style>
.admin-menu .p-menu-item:not(.p-highlight):not(.p-disabled):not(:first-of-type) > .p-menu-item-content:has(a.router-link-active),
.admin-menu .p-menu-item:not(.p-highlight):not(.p-disabled):first-of-type > .p-menu-item-content:has(a.router-link-exact-active) {
  color: var(--p-menu-item-focus-color);
  background: var(--p-menu-item-focus-background);
}
</style>

<style scoped></style>