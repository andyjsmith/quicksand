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
  },
  {
    separator: true
  },
  {
    label: "Settings",
    icon: mdiCog,
    route: "/settings"
  },
  {
    label: "Profile",
    icon: mdiAccount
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
        <div class="text-center my-5 flex items-center justify-center">
          <RouterLink class="flex items-center text-xl font-semibold" to="/">
            <MdIcon :i="mdiTimerSand" size="30" />
            Quicksand
          </RouterLink>
        </div>
      </template>
      <template #item="{ item, props }">
        <RouterLink v-if="item.route" :to="item.route" class="p-menu-item-link gap-2">
          <MdIcon v-if="item.icon" :i="item.icon" size="1.2lh" />
          {{ item.label }}
          <Badge v-if="item.badge" severity="contrast">{{ item.badge }}</Badge>
        </RouterLink>
        <a v-else :href="item.url" :target="item.target" class="p-menu-item-link gap-2" v-bind="props.action">
          <MdIcon v-if="item.icon" :i="item.icon" size="1.2lh" />
          {{ item.label }}
        </a>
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
  border-radius: 0;
  border: none;
  border-right: 1px solid var(--p-menu-border-color);
  overflow: auto;
  padding-left: 0.4rem;
  padding-right: 0.4rem;
  min-width: 16rem;
}

.sidebar.p-menu .p-menu-item:not(.p-highlight):not(.p-disabled) > .p-menu-item-content:hover,
.sidebar.p-menu .p-menu-item:not(.p-highlight):not(.p-disabled) > .p-menu-item-content:has(a.router-link-active) {
  color: var(--p-menu-item-focus-color);
  background: var(--p-menu-item-focus-background);
}

.sidebar .p-menu-list {
  gap: 0.5rem;
}

.sidebar .p-menu-item-content {
  border-radius: 0.7rem;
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