<script lang="ts" setup>
import {
  deleteDeployment,
  DeploymentStatus,
  restartDeployment,
  startDeployment,
  stopDeployment,
  suspendDeployment
} from "@/api/deployments";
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
  mdiInformation,
  mdiPause,
  mdiPlay,
  mdiRestart,
  mdiStop,
  mdiTrashCanOutline
} from "@mdi/js";
import Button from "primevue/button";
import Skeleton from "primevue/skeleton";
import { useConfirm } from "primevue/useconfirm";
import { onMounted, reactive, ref } from "vue";
import { RouterLink, useRouter } from "vue-router";
import Dialog from "primevue/dialog";
import { useTasksStore } from "@/stores/tasks.ts";
import { useDeploymentsStore } from "@/stores/deployments.ts";

const confirm = useConfirm();

const deployments = useDeploymentsStore();
const tasks = useTasksStore();

const router = useRouter();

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
      await deleteDeployment(deployment.id);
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
          await startDeployment(selectedDeployment.value.id);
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
          await stopDeployment(selectedDeployment.value.id);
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
          await restartDeployment(selectedDeployment.value.id);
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
          await suspendDeployment(selectedDeployment.value.id);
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
  <PageHeader :search="true" title="Deployments" />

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

  <div class="flex gap-5 flex-col">
    <Skeleton v-if="!deployments" height="4rem" width="10rem" />
    <div v-else-if="deployments.count === 0">You don't have any deployments.
      <RouterLink to="/templates">Deploy a template</RouterLink>
      .
    </div>

    <div class="flex gap-5 flex-wrap">
      <Card v-for="deployment in deployments.deployments" :key="deployment.id" class="template-tile">
        <template #content>
          <div class="flex gap-4 items-center">
            <div v-if="deployment.template_icon" class="h-20 aspect-square">
              <img :src="deployment.template_icon" alt="Template icon" class="min-h-full min-w-full" />
            </div>
            <div>
              <div class="text-2xl font-bold">{{ deployment.name }}</div>
              <div class="opacity-70">{{ deployment.template_name }}</div>
            </div>
          </div>

          <div class="mt-5 aspect-video w-full preview-image">
            <img
              v-if="thumbnails.has(deployment.id)" :src="thumbnails.get(deployment.id)"
              alt="Deployment preview" class="rounded-md aspect-video object-cover" />
            <div v-else class="rounded-md no-preview-image flex items-center flex-col aspect-video justify-center">
              <em class="opacity-80">No preview available</em>
            </div>
          </div>
        </template>
        <template #footer>
          <div class="flex gap-2">
            <Button
              v-if="deployment.status === DeploymentStatus.RUNNING" v-slot="slotProps" as-child
              severity="contrast">
              <RouterLink :class="(slotProps as any).class" :to="`/deployments/${deployment.id}`">
                <MdIcon :i="mdiConnection" size="1lh" />
                Connect
              </RouterLink>
            </Button>
            <Button v-else disabled severity="contrast">
              <MdIcon :i="mdiConnection" size="1lh" />
              <span v-if="deployment.status === DeploymentStatus.STOPPED">Stopped</span>
              <span v-else-if="deployment.status === DeploymentStatus.STOPPING">Stopping</span>
              <span v-else-if="deployment.status === DeploymentStatus.DELETING">Deleting</span>
              <span v-else-if="deployment.status === DeploymentStatus.DEPLOYING">Deploying</span>
              <span v-else-if="deployment.status === DeploymentStatus.STARTING">Starting</span>
              <span v-else-if="deployment.status === DeploymentStatus.SUSPENDED">Suspended</span>
              <span v-else-if="deployment.status === DeploymentStatus.SUSPENDING">Suspending</span>
              <span v-else-if="deployment.status === DeploymentStatus.FAILED">Failed</span>
              <span v-else>Unknown Status</span>
            </Button>
            <Button aria-haspopup="true" severity="secondary" text @click="openDeploymentMenu(deployment.id, $event)">
              <MdIcon :i="mdiDotsVertical" />
            </Button>
          </div>
        </template>
      </Card>
    </div>
  </div>
</template>

<style scoped>
.no-preview-image {
  background-color: var(--p-highlight-background);
}

.preview-image > * {
  height: 216px;
  /* width: 384px; */
}
</style>