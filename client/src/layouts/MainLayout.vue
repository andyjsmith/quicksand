<script lang="ts" setup>
import MdIcon from "@/components/MdIcon.vue";
import { mdiAccount, mdiCog, mdiHome, mdiMonitor, mdiNote, mdiShield, mdiSwapHorizontal, mdiTimerSand } from "@mdi/js";
import Menu from "primevue/menu";
import type { MenuItem } from "primevue/menuitem";
import { onMounted, ref } from "vue";
import ProgressBar from "primevue/progressbar";
import { useTasksStore } from "@/stores/tasks.ts";
import { useDeploymentsStore } from "@/stores/deployments.ts";
import { storeToRefs } from "pinia";

const tasks = useTasksStore();
const deployments = useDeploymentsStore();
const deploymentsRefs = storeToRefs(deployments);

const items = ref<MenuItem[]>([
  {
    label: "Home",
    icon: mdiHome,
    route: "/"
  },
  {
    label: "Deployments",
    icon: mdiMonitor,
    route: "/deployments",
    badge: deploymentsRefs.count
  },
  {
    label: "Templates",
    icon: mdiNote,
    route: "/templates"
  },
  {
    label: "File Transfer",
    icon: mdiSwapHorizontal,
    route: "/files"
  },
  {
    label: "Administration",
    icon: mdiShield,
    route: "/admin"
  }
]);

onMounted(() => {
  tasks.startSync();
  deployments.update();
});
</script>

<template>
  <div class="flex h-screen">
    <Menu :model="items" class="sidebar">
      <template #start>
        <RouterLink class="brand" to="/">
          <div class="brand-mark">
            <MdIcon :i="mdiTimerSand" size="22" />
          </div>
          <div class="brand-text">
            <span class="brand-name">Quicksand</span>
            <span class="brand-sub">Analysis Sandbox</span>
          </div>
        </RouterLink>
      </template>
      <template #item="{ item, props }">
        <RouterLink v-if="item.route" :to="item.route" class="p-menu-item-link gap-2.5">
          <MdIcon v-if="item.icon" :i="item.icon" size="1.2lh" />
          {{ item.label }}
          <Badge v-if="item.badge" class="ml-auto" severity="contrast">{{ item.badge }}</Badge>
        </RouterLink>
        <a v-else :href="item.url" :target="item.target" class="p-menu-item-link gap-2.5" v-bind="props.action">
          <MdIcon v-if="item.icon" :i="item.icon" size="1.2lh" />
          {{ item.label }}
        </a>
      </template>
      <template #end>
        <div class="sidebar-footer">
          <RouterLink class="footer-item" to="/settings">
            <MdIcon :i="mdiCog" size="1.2lh" />
            Settings
          </RouterLink>
          <div class="profile-chip">
            <div class="avatar">
              <MdIcon :i="mdiAccount" size="1.2lh" />
            </div>
            <div class="min-w-0 leading-tight">
              <div class="truncate font-medium">My Account</div>
              <div class="truncate text-xs opacity-55">View profile</div>
            </div>
          </div>
        </div>
      </template>
    </Menu>

    <div class="flex-auto overflow-auto p-6">
      <div class="content">
        <main>
          <slot></slot>
        </main>
      </div>
    </div>

    <div class="tasks-container">
      <TransitionGroup name="tasks" tag="div">
        <div v-for="task in tasks.tasks" :key="task.id" class="task flex flex-col p-4 gap-4 w-full rounded-lg">
          <strong>{{ task.type }}</strong>
          <ProgressBar
            :mode="task.progress === -1 ? 'indeterminate' : 'determinate'" :show-value="false"
            :style="{ height: '4px' }" :value="task.progress" />
          <label v-if="task.stage" class="text-sm font-bold">{{ task.stage }}</label>
        </div>
      </TransitionGroup>
    </div>
  </div>
</template>

<style>
.sidebar {
  display: flex;
  flex-direction: column;
  border-radius: 0;
  border: none;
  border-right: 1px solid var(--p-content-border-color);
  overflow: hidden;
  padding: 0.5rem;
  min-width: 16rem;
  background-color: var(--p-content-background);
}

/* Brand */
.sidebar .brand {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 0.85rem 0.6rem 0.95rem;
  margin-bottom: 0.35rem;
  border-bottom: 1px solid var(--p-content-border-color);
}

.sidebar .brand-mark {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  height: 2.3rem;
  width: 2.3rem;
  border-radius: 0.65rem;
  color: var(--p-primary-color);
  background-color: color-mix(in srgb, var(--p-primary-color), transparent 86%);
}

.sidebar .brand-text {
  display: flex;
  flex-direction: column;
  line-height: 1.15;
}

.sidebar .brand-name {
  font-size: 1.15rem;
  font-weight: 700;
}

.sidebar .brand-sub {
  font-size: 0.65rem;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  opacity: 0.5;
}

/* Nav list */
.sidebar .p-menu-list {
  flex: 1 1 auto;
  overflow-y: auto;
  gap: 0.2rem;
}

.sidebar .p-menu-item-content {
  border-radius: 0.6rem;
  transition: background-color 0.15s, color 0.15s;
}

.sidebar .p-menu-item-link {
  padding: 0.6rem 0.7rem;
}

.sidebar.p-menu .p-menu-item:not(.p-highlight):not(.p-disabled) > .p-menu-item-content:hover {
  color: var(--p-menu-item-focus-color);
  background: var(--p-highlight-background);
}

/* Active route: highlight + primary accent. Home (first item) only matches on
   an exact route so it isn't always active as a prefix of every path. */
.sidebar .p-menu-item:not(:first-of-type) > .p-menu-item-content:has(a.router-link-active),
.sidebar .p-menu-item:first-of-type > .p-menu-item-content:has(a.router-link-exact-active) {
  color: var(--p-primary-color);
  background: var(--p-highlight-background);
  font-weight: 600;
}

/* Footer */
.sidebar .sidebar-footer {
  margin-top: 0.5rem;
  padding-top: 0.5rem;
  border-top: 1px solid var(--p-content-border-color);
  display: flex;
  flex-direction: column;
  gap: 0.15rem;
}

.sidebar .footer-item {
  display: flex;
  align-items: center;
  gap: 0.7rem;
  padding: 0.6rem 0.7rem;
  border-radius: 0.6rem;
  transition: background-color 0.15s, color 0.15s;
}

.sidebar .footer-item:hover {
  background: var(--p-highlight-background);
}

.sidebar .footer-item.router-link-active {
  color: var(--p-primary-color);
  background: var(--p-highlight-background);
  font-weight: 600;
}

.sidebar .profile-chip {
  display: flex;
  align-items: center;
  gap: 0.65rem;
  padding: 0.5rem 0.6rem;
  margin-top: 0.1rem;
  border-radius: 0.6rem;
  cursor: pointer;
  transition: background-color 0.15s;
}

.sidebar .profile-chip:hover {
  background: var(--p-highlight-background);
}

.sidebar .avatar {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  height: 2.1rem;
  width: 2.1rem;
  border-radius: 999px;
  color: var(--p-text-color);
  background: var(--p-highlight-background);
}
</style>

<style scoped>
.content {
  max-width: 1200px;
  margin-left: auto;
  margin-right: auto;
}

.tasks-container {
  position: fixed;
  right: 20px;
  bottom: 20px;
  z-index: 1104;
  width: var(--p-toast-width);
  white-space: pre-line;
  word-break: break-word;
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.tasks-container .task {
  border: 1px solid var(--p-menu-border-color);
  background-color: var(--p-content-background);
}

.tasks-move, /* apply transition to moving elements */
.tasks-enter-active,
.tasks-leave-active {
  transition: all 0.5s ease;
}

.tasks-enter-from,
.tasks-leave-to {
  opacity: 0;
  transform: translateX(30px);
}

/* ensure leaving items are taken out of layout flow so that moving
   animations can be calculated correctly. */
.tasks-leave-active {
  position: absolute;
}
</style>