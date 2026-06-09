<script lang="ts" setup>
import PageHeader from "@/components/PageHeader.vue";
import { api } from "@/api/api";
import type { Networks, Template } from "@/models";
import { computed, onMounted, reactive, ref } from "vue";
import { mdiChip, mdiInformation, mdiMemory, mdiNote, mdiPlay, mdiShield, mdiWeb } from "@mdi/js";
import MdIcon from "@/components/MdIcon.vue";
import Select from "primevue/select";
import Button from "primevue/button";
import Dialog from "primevue/dialog";
import { useRouter } from "vue-router";
import { useTasksStore } from "@/stores/tasks.ts";
import { useTemplatesStore } from "@/stores/templates.ts";

const router = useRouter();
const tasks = useTasksStore();
const templates = useTemplatesStore();

const searchValue = ref("");
const filteredTemplates = computed(() => {
  return templates.templates.filter(t => t.name.toLowerCase().includes(searchValue.value.toLowerCase()) || t.subtitle.toLowerCase().includes(searchValue.value.toLowerCase()));
});

onMounted(() => {
  templates.update();
});


const selectedTemplate = ref<Template>();
const infoDialogVisible = ref(false);

const networks = ref<Networks | undefined>();

type NetworkOption = {
  label: string;
  value: string;
  icon?: string;
}

type DeployOptions = {
  name: string;
  network: string;
  cpus: number;
  memory: number;
}

const deployOptions = reactive<DeployOptions>({
  name: "",
  network: "",
  cpus: 2,
  memory: 4096
});

const deployMemoryToGb = computed(() => deployOptions.memory / 1024);

const networkOptions = computed<NetworkOption[]>(() => {
  if (!networks.value) {
    return [];
  }

  const availableNetworks = [];

  if (networks.value.internet) {
    availableNetworks.push({ label: "Internet", value: "internet", icon: mdiWeb });
  }
  if (networks.value.isolated) {
    availableNetworks.push({ label: "Isolated", value: "isolated", icon: mdiShield });
  }

  for (const customNetwork of networks.value.custom) {
    if (customNetwork.enabled) {
      availableNetworks.push({ label: customNetwork.name, value: customNetwork.id });
    }
  }

  return availableNetworks;
});

const deployDialogVisible = ref(false);

const deployNetwork = ref<NetworkOption | undefined>();

async function openDeployDialog(template: Template) {
  deployDialogVisible.value = true;
  selectedTemplate.value = template;

  networks.value = undefined;
  networks.value = await api.network.list();
  if (networkOptions.value.length > 0) {
    deployNetwork.value = networkOptions.value[0];
  }
  deployNetwork.value = networkOptions.value[0];
}

async function deploy() {
  if (!selectedTemplate.value || !deployNetwork.value) {
    return;
  }

  const deployment = await api.template.deploy(selectedTemplate.value.id, deployNetwork.value.value, deployOptions.name);
  if (!deployment) {
    return;
  }

  tasks.startSync();
  await router.push("/deployments");
}
</script>

<template>
  <PageHeader v-model:search-value="searchValue" :search="true" title="Templates" />

  <!-- Loading skeletons -->
  <div v-if="templates.loading" class="template-tiles">
    <Card v-for="n in 4" :key="n" class="template-tile">
      <template #content>
        <div class="tile-body">
          <Skeleton class="tile-icon" size="3.5rem" />
          <div class="flex-1">
            <Skeleton class="mb-2" height="1.5rem" width="60%" />
            <Skeleton height="1rem" width="85%" />
          </div>
        </div>
      </template>
    </Card>
  </div>

  <div v-else>
    <div class="template-tiles">
      <Card v-for="template in filteredTemplates" :key="template.id" class="template-tile">
        <template #content>
          <div class="tile-body">
            <div class="tile-icon">
              <img v-if="template.icon" :src="template.icon" alt="Template icon" />
              <MdIcon v-else :i="mdiNote" size="1.6lh" />
            </div>
            <div class="min-w-0 flex-1">
              <div class="tile-name truncate">{{ template.name }}</div>
              <div class="tile-sub truncate">{{ template.subtitle }}</div>
            </div>
          </div>
        </template>
        <template #footer>
          <div class="flex gap-2">
            <Button class="grow gap-1.5" severity="contrast" @click="openDeployDialog(template)">
              <MdIcon :i="mdiPlay" size="1lh" />
              Deploy
            </Button>
            <Button
              v-tooltip.top="'Details'" severity="secondary" text
              @click="selectedTemplate = template; infoDialogVisible = true;">
              <MdIcon :i="mdiInformation" />
            </Button>
          </div>
        </template>
      </Card>
    </div>

    <div
      v-if="filteredTemplates.length === 0 && templates.count > 0"
      class="empty-state">
      No templates matched your search.
    </div>

    <div v-if="templates.count === 0" class="empty-state">
      No templates found.
    </div>

    <!-- Info dialog -->
    <Dialog v-model:visible="infoDialogVisible" :style="{ width: '50rem' }" maximizable modal>
      <template #header>
        <div class="flex items-center gap-3">
          <div class="dialog-icon">
            <img v-if="selectedTemplate?.icon" :src="selectedTemplate.icon" alt="Template icon" />
            <MdIcon v-else :i="mdiNote" size="1.4lh" />
          </div>
          <div class="min-w-0">
            <div class="text-xl font-bold leading-tight truncate">{{ selectedTemplate?.name }}</div>
            <div class="text-sm opacity-60 truncate">{{ selectedTemplate?.subtitle }}</div>
          </div>
        </div>
      </template>

      <h3 class="mt-0 mb-2">Description</h3>
      <p v-if="selectedTemplate?.description">
        {{ selectedTemplate?.description }}
      </p>
      <p v-else class="opacity-60">
        <em>Not specified</em>
      </p>

      <Divider class="my-6" />

      <h3 class="mt-0 mb-3">Software</h3>
      <ul v-if="selectedTemplate?.software?.length" class="list-disc list-inside pl-4">
        <li v-for="software in selectedTemplate.software" :key="software">
          {{ software }}
        </li>
      </ul>
      <p v-else class="opacity-60">
        <em>Not specified</em>
      </p>
    </Dialog>

    <!-- Deploy dialog -->
    <Dialog v-model:visible="deployDialogVisible" :draggable="false" :style="{ width: '32rem' }" modal>
      <template #header>
        <div class="flex items-center gap-3">
          <div class="dialog-icon">
            <img v-if="selectedTemplate?.icon" :src="selectedTemplate.icon" alt="Template icon" />
            <MdIcon v-else :i="mdiNote" size="1.4lh" />
          </div>
          <div class="min-w-0">
            <div class="text-xl font-bold leading-tight truncate">Deploy {{ selectedTemplate?.name }}</div>
            <div class="text-sm opacity-60 truncate">{{ selectedTemplate?.subtitle }}</div>
          </div>
        </div>
      </template>

      <div class="input-group mb-5">
        <label for="name">Name</label>
        <InputText id="name" v-model="deployOptions.name" class="w-full" placeholder="Optional" type="text" />
      </div>
      <div class="input-group mb-6">
        <label for="network">Network</label>
        <Select
          id="network" v-model="deployNetwork" :loading="networks === undefined" :options="networkOptions"
          class="w-full" option-label="label" placeholder="Select a network">
          <template #option="{ option }">
            <div class="flex gap-2 w-full">
              <MdIcon :i="option.icon" size="1lh" />
              {{ option.label }}
            </div>
          </template>
          <template #value="{ value }">
            <div v-if="value" class="flex gap-2 w-full">
              <MdIcon :i="value.icon" size="1lh" />
              {{ value.label }}
            </div>
          </template>
        </Select>
      </div>

      <div class="resources">
        <div class="section-title">Resources</div>

        <div class="resource-row">
          <div class="resource-head">
            <span class="resource-label">
              <MdIcon :i="mdiChip" size="1.1lh" />
              CPU Cores
            </span>
            <span class="resource-value">{{ deployOptions.cpus }} vCPU</span>
          </div>
          <Slider v-model="deployOptions.cpus" :max="8" :min="1" :step="1" name="cpuCount" />
        </div>

        <div class="resource-row">
          <div class="resource-head">
            <span class="resource-label">
              <MdIcon :i="mdiMemory" size="1.1lh" />
              Memory
            </span>
            <span class="resource-value">{{ deployMemoryToGb }} GiB</span>
          </div>
          <Slider v-model="deployOptions.memory" :max="16 * 1024" :min="512" :step="512" name="memory" />
        </div>
      </div>

      <template #footer>
        <Button :disabled="!deployNetwork" class="w-full gap-2" @click="deploy">
          <MdIcon :i="mdiPlay" size="1lh" />
          Deploy
        </Button>
      </template>
    </Dialog>
  </div>
</template>

<style scoped>
.template-tiles {
  display: grid;
  gap: 1.25rem;
  grid-template-columns: repeat(auto-fill, minmax(24rem, 1fr));
}

.template-tile {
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

.empty-state {
  padding: 3rem 1rem;
  text-align: center;
  opacity: 0.6;
}

/* Dialogs */
.dialog-icon {
  display: flex;
  align-items: center;
  justify-content: center;
  flex: 0 0 auto;
  height: 2.75rem;
  width: 2.75rem;
  color: var(--p-primary-color);
}

.dialog-icon img {
  height: 100%;
  width: 100%;
  object-fit: contain;
}

.resources {
  padding: 1rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.7rem;
}

.section-title {
  font-size: 0.7rem;
  font-weight: 600;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  opacity: 0.55;
  margin-bottom: 1rem;
}

.resource-row + .resource-row {
  margin-top: 1.5rem;
}

.resource-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.75rem;
}

.resource-label {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
  font-weight: 500;
}

.resource-value {
  font-variant-numeric: tabular-nums;
  font-weight: 600;
  color: var(--p-primary-color);
}
</style>