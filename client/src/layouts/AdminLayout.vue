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
          <RouterLink :to="item.route" class="p-menu-item-link gap-2.5">
            <MdIcon v-if="item.icon" :i="item.icon" size="1.2lh" />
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
.admin-menu {
  min-width: 15rem;
  align-self: flex-start;
  position: sticky;
  top: 1.5rem;
  padding: 0.5rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.8rem;
  background-color: var(--p-content-background);
}

.admin-menu .p-menu-list {
  gap: 0.15rem;
}

.admin-menu .p-menu-submenu-label {
  padding: 0.85rem 0.7rem 0.35rem;
  font-size: 0.66rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  opacity: 0.5;
}

.admin-menu .p-menu-item-content {
  border-radius: 0.6rem;
  transition: background-color 0.15s, color 0.15s;
}

.admin-menu .p-menu-item-link {
  padding: 0.55rem 0.7rem;
}

.admin-menu .p-menu-item:not(.p-highlight):not(.p-disabled) > .p-menu-item-content:hover {
  background: var(--p-highlight-background);
}

.admin-menu .p-menu-item:not(.p-highlight):not(.p-disabled):not(:first-of-type) > .p-menu-item-content:has(a.router-link-active),
.admin-menu .p-menu-item:not(.p-highlight):not(.p-disabled):first-of-type > .p-menu-item-content:has(a.router-link-exact-active) {
  color: var(--p-primary-color);
  background: var(--p-highlight-background);
  font-weight: 600;
}
</style>

<style scoped></style>