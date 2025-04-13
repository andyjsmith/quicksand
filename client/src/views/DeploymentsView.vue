<script setup lang="ts">
import { deleteDeployment, getDeployments } from "@/api/deployments";
import MdIcon from "@/components/MdIcon.vue";
import PageHeader from "@/components/PageHeader.vue";
import { timeAgo } from "@/helpers";
import type { Deployment, Template } from "@/models";
import {
  mdiChip,
  mdiConnection,
  mdiContentCopy,
  mdiDotsVertical,
  mdiFileDownload,
  mdiInformation,
  mdiPause,
  mdiPlay,
  mdiRefresh,
  mdiRestart,
  mdiStop,
  mdiTrashCanOutline
} from "@mdi/js";
import Button from "primevue/button";
import Skeleton from "primevue/skeleton";
import { useConfirm } from "primevue/useconfirm";
import { onMounted, reactive, ref } from "vue";
import { RouterLink } from "vue-router";
import { startTaskSync } from "@/api/tasks.ts";
import Dialog from "primevue/dialog";

const confirm = useConfirm();

const deployments = ref<Deployment[] | null>(null);

function deploymentStatusString(deployment: Deployment) {
  if (deployment.completed && deployment.successful) {
    return "Running";
  } else if (deployment.completed && !deployment.successful) {
    return "Failed";
  } else if (!deployment.completed) {
    return "Deploying";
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
      await deleteDeployment(deployment.id);
      startTaskSync();
      deployments.value = await getDeployments();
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
        icon: mdiPlay
      },
      {
        label: "Stop",
        icon: mdiStop
      },
      {
        label: "Reboot",
        icon: mdiRestart
      },
      {
        label: "Suspend",
        icon: mdiPause
      },
      {
        label: "Transfer Files",
        icon: mdiFileDownload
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
  selectedDeployment.value = deployments.value?.find(e => e.id === id);
};

const thumbnails = reactive(new Map<string, string>());

function loadThumbnails() {
  // Get thumbnails for each deployment
  if (deployments.value === null) return;
  for (const deployment of deployments.value) {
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
    if (deployments.value.find(d => d.id === id)) continue;
    localStorage.removeItem(key);
  }
}

onMounted(async () => {
  deployments.value = await getDeployments();
  loadThumbnails();
});

</script>

<template>
  <PageHeader title="Deployments" :search="true" />

  <Menu ref="deploymentMenu" :model="deploymentMenuItems" :popup="true" class="w-full md:w-60">
    <template #item="{ item, props }">
      <a class="flex items-center" v-bind="props.action" @click="item.action">
        <MdIcon :i="item.icon" size="1lh" />
        <span>{{ item.label }}</span>
      </a>
    </template>
  </Menu>

  <Dialog v-model:visible="infoDialogVisible" maximizable modal :header="selectedDeployment?.name"
          :style="{ width: '50rem' }">
    <h3 class="mb-2">ID</h3>
    <p>{{ selectedDeployment?.id }}</p>
    <h3 class="mb-2">CPU Usage</h3>
    <p>TODO</p>
  </Dialog>

  <div class="flex gap-5 flex-col">
    <Skeleton v-if="!deployments" width="10rem" height="4rem" />
    <div v-else-if="deployments.length === 0">You don't have any deployments.
      <RouterLink to="/templates">Deploy a template</RouterLink>
      .
    </div>

    <div class="flex gap-5 flex-wrap">
      <Card class="template-tile" v-for="deployment in deployments" :key="deployment.id">
        <template #content>
          <div class="flex gap-4 items-center">
            <div class="h-20 aspect-square" v-if="deployment.template_icon">
              <img :src="deployment.template_icon" class="min-h-full min-w-full" />
            </div>
            <div>
              <div class="text-2xl font-bold">{{ deployment.name }}</div>
              <div class="opacity-70">{{ deployment.template_name }}</div>
            </div>
          </div>

          <div class="mt-5 aspect-video w-full preview-image">
            <img v-if="thumbnails.has(deployment.id)" :src="thumbnails.get(deployment.id)" class="rounded-md aspect-video object-cover" />
            <div v-else class="rounded-md no-preview-image flex items-center flex-col aspect-video justify-center">
              <em class="opacity-80">No preview available</em>
            </div>
          </div>
        </template>
        <template #footer>
          <div class="flex gap-2">
            <Button severity="contrast" asChild v-slot="slotProps">
              <RouterLink :to="`/deployments/${deployment.id}`" :class="slotProps.class">
                <MdIcon :i="mdiConnection" size="1lh" />
                Connect
              </RouterLink>
            </Button>
            <Button severity="secondary" text @click="openDeploymentMenu(deployment.id, $event)" aria-haspopup="true">
              <MdIcon :i="mdiDotsVertical" />
            </Button>
          </div>
        </template>
      </Card>
    </div>

    <!-- TODO: should? use CSS grid to align items in the cards -->
    <div v-for="deployment in deployments" :key="deployment.id" class="deployment-card flex justify-between">
      <div class="h-4/5 aspect-square">
        <img v-if="deployment.template_icon" :src="deployment.template_icon" class="min-h-full min-w-full" />
      </div>
      <RouterLink :to="`/templates/${deployment.template_id}`" v-tooltip="'Go to template'" class="flex-1">
        {{ deployment.template_name || "[Unknown]" }}
      </RouterLink>

      <div class="list-properties">
        <div>
          <div class="property-key">Status</div>
          <div class="property-value">{{ deploymentStatusString(deployment) }}</div>
        </div>
        <div>
          <div class="property-key">Created</div>
          <div class="property-value" v-tooltip.top="(new Date(deployment.created_at)).toLocaleString()">
            {{ timeAgo((new Date()).getTime() - (new Date(deployment.created_at)).getTime()) }}
          </div>
        </div>
        <div>
          <div class="property-key">ID</div>
          <div class="property-value">{{ deployment.id }}</div>
        </div>
      </div>
      <div class="flex gap-3 mt-1 flex-1 justify-end items-center deployment-controls">
        <Button label="Destroy" severity="danger" @click="destroy($event, deployment)" text v-tooltip.top="'Destroy'">
          <MdIcon :i="mdiTrashCanOutline" width="1.1lh" height="1.1lh" class="py-0" />
        </Button>
        <Button label="Stop" text v-tooltip.top="'Stop'">
          <MdIcon :i="mdiStop" width="1.1lh" height="1.1lh" class="py-0" />
        </Button>
        <Button label="Reboot" text v-tooltip.top="'Reboot'">
          <MdIcon :i="mdiRefresh" width="1.1lh" height="1.1lh" class="py-0" />
        </Button>
        <Button label="Pause" text v-tooltip.top="'Suspend'">
          <MdIcon :i="mdiPause" width="1.1lh" height="1.1lh" class="py-0" />
        </Button>
        <RouterLink :to="`/deployments/${deployment.id}`">
          <Button label="Connect"></Button>
        </RouterLink>
      </div>
    </div>
  </div>
</template>

<style scoped>
.deployment-card {
  padding: 1.25rem;
  border: 1px solid var(--p-menu-border-color);
  border-radius: 12px;
}


.list-properties {
  display: flex;
  justify-content: center;
  align-items: center;
  flex-wrap: wrap;

  & > div {
    margin-left: 1rem;
    margin-right: 1rem;
    text-align: center;
  }
}

.property-key {
  font-size: 12px;
  color: #b5b5b5;
}

.property-value::after {
  /* Extra space added so that element still takes up space, otherwise header jumps down */
  content: "\200b";
  visibility: hidden;
}

.deployment-controls > button {
  padding: 0.3rem;
}

.no-preview-image {
  background-color: var(--p-highlight-background);
}

.preview-image > * {
  height: 216px;
  /* width: 384px; */
}
</style>