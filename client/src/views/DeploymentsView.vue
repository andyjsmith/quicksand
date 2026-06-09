<script lang="ts" setup>
import MdIcon from "@/components/MdIcon.vue";
import PageHeader from "@/components/PageHeader.vue";
import { timeAgo } from "@/helpers";
import type { Deployment } from "@/models";
import {
  mdiChip,
  mdiConnection,
  mdiContentCopy,
  mdiDotsVertical,
  mdiFileDownload,
  mdiImageOffOutline,
  mdiInformation,
  mdiMonitor,
  mdiPause,
  mdiPlay,
  mdiRestart,
  mdiStop,
  mdiTrashCanOutline
} from "@mdi/js";
import Button from "primevue/button";
import Skeleton from "primevue/skeleton";
import { useConfirm } from "primevue/useconfirm";
import { computed, onMounted, reactive, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import Dialog from "primevue/dialog";
import { useTasksStore } from "@/stores/tasks.ts";
import { useDeploymentsStore } from "@/stores/deployments.ts";
import { api } from "@/api/api.ts";
import { DeploymentStatus } from "@/models";

const confirm = useConfirm();

const deployments = useDeploymentsStore();
const tasks = useTasksStore();

const router = useRouter();

const searchValue = ref("");
const filteredDeployments = computed(() => {
  const query = searchValue.value.toLowerCase();
  return deployments.deployments.filter(d =>
    d.name.toLowerCase().includes(query) || d.template_name.toLowerCase().includes(query)
  );
});

const transitionalStatuses: string[] = [
  DeploymentStatus.DEPLOYING,
  DeploymentStatus.STARTING,
  DeploymentStatus.STOPPING,
  DeploymentStatus.SUSPENDING,
  DeploymentStatus.DELETING
];

function isTransitional(status: string): boolean {
  return transitionalStatuses.includes(status);
}

function statusLabel(status: string): string {
  switch (status) {
    case DeploymentStatus.RUNNING: return "Running";
    case DeploymentStatus.STOPPED: return "Stopped";
    case DeploymentStatus.STOPPING: return "Stopping";
    case DeploymentStatus.DELETING: return "Deleting";
    case DeploymentStatus.DEPLOYING: return "Deploying";
    case DeploymentStatus.STARTING: return "Starting";
    case DeploymentStatus.SUSPENDED: return "Suspended";
    case DeploymentStatus.SUSPENDING: return "Suspending";
    case DeploymentStatus.FAILED: return "Failed";
    default: return "Unknown";
  }
}

function statusColor(status: string): string {
  switch (status) {
    case DeploymentStatus.RUNNING: return "#4ade80"; // green
    case DeploymentStatus.SUSPENDED: return "#fbbf24"; // amber
    case DeploymentStatus.FAILED: return "#f87171"; // red
    case DeploymentStatus.STOPPED: return "#a3a3a3"; // neutral
    default: return "#60a5fa"; // blue (transitional)
  }
}

async function destroy(event: MouseEvent, deployment: Deployment) {
  confirm.require({
    target: event.currentTarget as HTMLElement,
    header: "Destroy Deployment",
    message: "Are you sure you want to PERMANENTLY destroy this deployment?",
    group: "dialog",
    rejectProps: {
      label: "Cancel",
      severity: "secondary",
      outlined: true
    },
    acceptProps: {
      label: "Destroy",
      severity: "danger"
    },
    accept: async () => {
      await api.deployment.remove(deployment.id);
      tasks.startSync();
      await deployments.update();
    }
  });
}

const deploymentMenu = ref();
const deploymentMenuItems = ref([
  {
    label: "Controls",
    items: [
      {
        label: "Destroy",
        icon: mdiTrashCanOutline,
        action: (event: MouseEvent) => {
          if (!selectedDeployment.value) return;
          destroy(event, selectedDeployment.value);
        }
      },
      {
        label: "Start",
        icon: mdiPlay,
        action: async () => {
          if (!selectedDeployment.value) return;
          await api.deployment.start(selectedDeployment.value.id);
          tasks.startSync();
        },
        enabled: () =>
          selectedDeployment.value?.status === DeploymentStatus.STOPPED ||
          selectedDeployment.value?.status === DeploymentStatus.SUSPENDED
      },
      {
        label: "Stop",
        icon: mdiStop,
        action: async () => {
          if (!selectedDeployment.value) return;
          await api.deployment.stop(selectedDeployment.value.id);
          tasks.startSync();
        },
        enabled: () =>
          selectedDeployment.value?.status == DeploymentStatus.RUNNING ||
          selectedDeployment.value?.status === DeploymentStatus.SUSPENDED
      },
      {
        label: "Reboot",
        icon: mdiRestart,
        action: async () => {
          if (!selectedDeployment.value) return;
          await api.deployment.restart(selectedDeployment.value.id);
          tasks.startSync();
        },
        enabled: () =>
          selectedDeployment.value?.status == DeploymentStatus.RUNNING ||
          selectedDeployment.value?.status === DeploymentStatus.SUSPENDED
      },
      {
        label: "Suspend",
        icon: mdiPause,
        action: async () => {
          if (!selectedDeployment.value) return;
          await api.deployment.suspend(selectedDeployment.value.id);
          tasks.startSync();
        },
        enabled: () => selectedDeployment.value?.status == DeploymentStatus.RUNNING
      },
      {
        label: "Transfer Files",
        icon: mdiFileDownload,
        action: () => {
          if (!selectedDeployment.value) return;
          router.push(`/files?deployment=${selectedDeployment.value.id}`);
        }
      }
    ]
  },
  {
    label: "Advanced",
    items: [
      {
        label: "Create Clone",
        icon: mdiContentCopy
      },
      {
        label: "Memory Dump",
        icon: mdiChip
      },
      {
        label: "Information",
        icon: mdiInformation,
        action: () => {
          infoDialogVisible.value = true;
        }
      }
    ]
  }
]);

const selectedDeployment = ref<Deployment>();
const infoDialogVisible = ref(false);

const openDeploymentMenu = (id: string, event: MouseEvent) => {
  deploymentMenu.value.toggle(event);
  selectedDeployment.value = deployments.deployments?.find(e => e.id === id);
};

const thumbnails = reactive(new Map<string, string>());

function loadThumbnails() {
  // Get thumbnails for each deployment
  console.log(deployments.deployments);
  if (deployments.deployments.length === 0) return;
  for (const deployment of deployments.deployments) {
    const thumbnail = localStorage.getItem(`thumbnail:${deployment.id}`);
    if (thumbnail !== null) {
      thumbnails.set(deployment.id, thumbnail);
    } else {
      thumbnails.delete(deployment.id);
    }
  }

  // Remove obsolete thumbnails
  for (let i = 0; i < localStorage.length; i++) {
    const key = localStorage.key(i);
    if (key === null || !key.startsWith("thumbnail:")) continue;
    const id = key.slice("thumbnail:".length);
    if (deployments.deployments.find(d => d.id === id)) continue;
    localStorage.removeItem(key);
  }
}

onMounted(async () => {
  await deployments.update();
  loadThumbnails();
});

</script>

<template>
  <PageHeader v-model:search-value="searchValue" :search="true" title="Deployments" />

  <Menu ref="deploymentMenu" :model="deploymentMenuItems" :popup="true" class="w-full md:w-60">
    <template #item="{ item, props }">
      <a v-if="!item.enabled || item.enabled()" class="flex items-center" v-bind="props.action" @click="item.action">
        <MdIcon v-if="item.icon" :i="item.icon" size="1lh" />
        <span>{{ item.label }}</span>
      </a>
    </template>
  </Menu>

  <Dialog
    v-model:visible="infoDialogVisible" :header="selectedDeployment?.name" :style="{ width: '50rem' }" maximizable
    modal>
    <div v-tooltip.top="(new Date(selectedDeployment?.created_at + 'Z' || 0)).toLocaleString()">
      Created {{ timeAgo((new Date()).getTime() - (new Date(selectedDeployment?.created_at + "Z" || 0)).getTime()) }}
    </div>
    <h3 class="mb-2">ID</h3>
    <p>{{ selectedDeployment?.id }}</p>
    <h3 class="mb-2">CPU Usage</h3>
    <p>TODO</p>
  </Dialog>

  <!-- Loading skeletons -->
  <div v-if="deployments.loading" class="deployment-tiles">
    <Card v-for="n in 3" :key="n" class="deployment-tile">
      <template #content>
        <div class="tile-body">
          <Skeleton class="tile-icon" size="3.5rem" />
          <div class="flex-1">
            <Skeleton class="mb-2" height="1.5rem" width="55%" />
            <Skeleton height="1rem" width="75%" />
          </div>
        </div>
        <Skeleton class="mt-5 w-full" height="11rem" />
      </template>
    </Card>
  </div>

  <div v-else-if="deployments.count === 0" class="empty-state">
    You don't have any deployments.
    <RouterLink to="/templates">Deploy a template</RouterLink>.
  </div>

  <template v-else>
    <div class="deployment-tiles">
      <Card v-for="deployment in filteredDeployments" :key="deployment.id" class="deployment-tile">
        <template #content>
          <div class="tile-body">
            <div class="tile-icon">
              <img v-if="deployment.template_icon" :src="deployment.template_icon" alt="Template icon" />
              <MdIcon v-else :i="mdiMonitor" size="1.6lh" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="tile-name truncate">{{ deployment.name }}</div>
              <div class="tile-sub truncate">{{ deployment.template_name }}</div>
            </div>
            <div class="status-pill" :style="{ color: statusColor(deployment.status) }">
              <span :class="{ pulse: isTransitional(deployment.status) }" class="status-dot"></span>
              {{ statusLabel(deployment.status) }}
            </div>
          </div>

          <div class="preview mt-5">
            <img
              v-if="thumbnails.has(deployment.id)" :src="thumbnails.get(deployment.id)"
              alt="Deployment preview" />
            <div v-else class="preview-empty">
              <MdIcon :i="mdiImageOffOutline" size="1.6lh" />
              <em>No preview available</em>
            </div>
          </div>
        </template>
        <template #footer>
          <div class="flex gap-2">
            <Button
              v-if="deployment.status === DeploymentStatus.RUNNING" v-slot="slotProps" as-child class="grow"
              severity="contrast">
              <RouterLink :class="(slotProps as any).class" :to="`/deployments/${deployment.id}`">
                <MdIcon :i="mdiConnection" size="1lh" />
                Connect
              </RouterLink>
            </Button>
            <Button v-else class="grow gap-1.5" disabled severity="contrast">
              <MdIcon :i="mdiConnection" size="1lh" />
              {{ statusLabel(deployment.status) }}
            </Button>
            <Button aria-haspopup="true" severity="secondary" text @click="openDeploymentMenu(deployment.id, $event)">
              <MdIcon :i="mdiDotsVertical" />
            </Button>
          </div>
        </template>
      </Card>
    </div>

    <div v-if="filteredDeployments.length === 0 && deployments.count > 0" class="empty-state">
      No deployments matched your search.
    </div>
  </template>
</template>

<style scoped>
.deployment-tiles {
  display: grid;
  gap: 1.25rem;
  grid-template-columns: repeat(auto-fill, minmax(22rem, 1fr));
}

.deployment-tile {
  margin-bottom: 0;
}

.tile-body {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.tile-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  height: 3.5rem;
  width: 3.5rem;
  color: var(--p-primary-color);
}

.tile-icon img {
  height: 100%;
  width: 100%;
  object-fit: contain;
}

.tile-name {
  font-size: 1.35rem;
  font-weight: 700;
  line-height: 1.2;
}

.tile-sub {
  opacity: 0.65;
}

/* Status pill — colour comes from inline style, tint derived from it */
.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  flex: 0 0 auto;
  align-self: flex-start;
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  font-size: 0.72rem;
  font-weight: 600;
  white-space: nowrap;
  background-color: color-mix(in srgb, currentColor, transparent 88%);
}

.status-dot {
  height: 0.5rem;
  width: 0.5rem;
  flex: 0 0 auto;
  border-radius: 999px;
  background-color: currentColor;
}

.status-dot.pulse {
  animation: status-pulse 1.6s infinite;
}

@keyframes status-pulse {
  0% { box-shadow: 0 0 0 0 color-mix(in srgb, currentColor, transparent 30%); }
  70% { box-shadow: 0 0 0 0.35rem transparent; }
  100% { box-shadow: 0 0 0 0 transparent; }
}

/* Preview thumbnail */
.preview {
  width: 100%;
  aspect-ratio: 16 / 9;
  border-radius: 0.5rem;
  overflow: hidden;
}

.preview img {
  height: 100%;
  width: 100%;
  object-fit: cover;
}

.preview-empty {
  display: flex;
  flex-direction: column;
  align-items: center;
  justify-content: center;
  gap: 0.4rem;
  height: 100%;
  width: 100%;
  background-color: var(--p-highlight-background);
  opacity: 0.55;
}

.preview-empty em {
  font-size: 0.85rem;
}

.empty-state {
  padding: 3rem 1rem;
  text-align: center;
  opacity: 0.6;
}
</style>