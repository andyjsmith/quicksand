<script lang="ts" setup>
import { deployTemplate, getTemplates } from "@/api/templates";
import PageHeader from "@/components/PageHeader.vue";
import type { Networks, Template } from "@/models";
import { computed, onMounted, reactive, ref } from "vue";
import { mdiChip, mdiInformation, mdiMemory, mdiPlay, mdiShield, mdiWeb } from "@mdi/js";
import MdIcon from "@/components/MdIcon.vue";
import Select from "primevue/select";
import Button from "primevue/button";
import Dialog from "primevue/dialog";
import { getNetworks } from "@/api/networks.ts";
import { useRouter } from "vue-router";
import { useTasksStore } from "@/stores/tasks.ts";

const router = useRouter();
const tasks = useTasksStore();

const allTemplates = ref<Template[] | undefined>();

const searchValue = ref("");
const filteredTemplates = computed(() => {
  if (!allTemplates.value) {
    return [];
  }
  return allTemplates.value.filter(t => t.name.toLowerCase().includes(searchValue.value.toLowerCase()) || t.subtitle.toLowerCase().includes(searchValue.value.toLowerCase()));
});

onMounted(async () => {
  allTemplates.value = await getTemplates();
});


const selectedTemplate = ref<Template>();
const infoDialogVisible = ref(false);

const deploymentId = ref<number>();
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


enum DeployStatus {
  NotDeployed = 0,
  Deploying = 1,
  Deployed = 2,
  Failed = 3
}

const deployDialogVisible = ref(false);

const deployNetwork = ref<NetworkOption | undefined>();

async function openDeployDialog(template: Template) {
  deployDialogVisible.value = true;
  selectedTemplate.value = template;

  networks.value = undefined;
  networks.value = await getNetworks();
  if (networkOptions.value.length > 0) {
    deployNetwork.value = networkOptions.value[0];
  }
  deployNetwork.value = networkOptions.value[0];
}

async function deploy() {
  if (!selectedTemplate.value || !deployNetwork.value) {
    return;
  }

  const deployment = await deployTemplate(selectedTemplate.value.id, deployNetwork.value.value, deployOptions.name);
  if (!deployment) {
    return;
  }

  tasks.startSync();
  await router.push("/deployments");
}
</script>

<template>
  <PageHeader v-model:search-value="searchValue" :search="true" title="Templates" />
  <div v-if="allTemplates === undefined">Loading...</div>
  <div v-else>
    <div class="template-tiles">
      <Card v-for="template in filteredTemplates" :key="template.id" class="template-tile">
        <template #content>
          <div class="flex gap-4 items-center">
            <div v-if="template.icon" class="h-20 aspect-square">
              <img :src="template.icon" class="min-h-full min-w-full" />
            </div>
            <div>
              <div class="text-2xl font-bold">{{ template.name }}</div>
              <div class="opacity-70">{{ template.subtitle }}</div>
            </div>
          </div>
        </template>
        <template #footer>
          <div class="flex gap-2">
            <Button severity="contrast" @click="openDeployDialog(template)">
              <MdIcon :i="mdiPlay" />
              Deploy
            </Button>
            <Button severity="secondary" text @click="() => {selectedTemplate = template; infoDialogVisible = true;}">
              <MdIcon :i="mdiInformation" />
            </Button>
          </div>
        </template>
      </Card>
    </div>

    <Dialog v-model:visible="infoDialogVisible" :header="selectedTemplate?.name" :style="{ width: '50rem' }" maximizable
            modal>
      <h3 class="mb-2">Description</h3>
      <p v-if="selectedTemplate?.description">
        {{ selectedTemplate?.description }}
      </p>
      <p v-else>
        <em>Not specified</em>
      </p>

      <Divider class="my-8" />

      <h3 class="mt-0">Software</h3>
      <ul v-if="selectedTemplate?.software" class="list-disc list-inside pl-4">
        <li v-for="software in selectedTemplate?.software" :key="software">
          {{ software }}
        </li>
      </ul>
      <p v-else>
        <em>Not specified</em>
      </p>
    </Dialog>

    <div v-if="filteredTemplates.length === 0 && allTemplates.length > 0">No templates matched your search.</div>

    <div v-if="allTemplates.length === 0">No templates found.</div>


    <Dialog v-model:visible="deployDialogVisible" :draggable="false" :header="'Deploy ' + selectedTemplate?.name"
            modal>
      <div class="input-group mb-5">
        <label for="name">Name</label>
        <InputText v-model="deployOptions.name" class="w-full" placeholder="Optional" type="text" />
      </div>
      <div class="input-group mb-5">
        <label for="network">Network</label>
        <Select id="network" v-model="deployNetwork" :loading="networks === undefined" :options="networkOptions"
                class="w-full" option-label="label" placeholder="Select a network">
          <template #option="{ option }">
            <div class="flex gap-2  w-full">
              <MdIcon :i="option.icon" size="1lh" />
              {{ option.label }}
            </div>
          </template>
          <template #value="{ value }">
            <div v-if="value" class="flex gap-2  w-full">
              <MdIcon :i="value.icon" size="1lh" />
              {{ value.label }}
            </div>
          </template>
        </Select>
      </div>

      <div class="card">
        <Accordion value="0">
          <AccordionPanel value="0">
            <AccordionHeader>More options</AccordionHeader>
            <AccordionContent>
              <div class="flex justify-between gap-2 mb-2">
                <label for="cpuCount">CPU Cores</label>
                <div>{{ deployOptions.cpus }} vCPU</div>
              </div>
              <div class="flex gap-4 mb-4 items-center">
                <MdIcon :i="mdiMemory" class="shrink" />
                <Slider v-model="deployOptions.cpus" :max="8" :min="1" :step="1" class="grow" name="cpuCount" />
              </div>

              <div class="flex justify-between gap-2 mb-2">
                <label for="memory">Memory</label>
                <div>{{ deployMemoryToGb }} GiB</div>
              </div>
              <div class="flex gap-4 mb-4 items-center">
                <MdIcon :i="mdiChip" class="shrink" />
                <Slider v-model="deployOptions.memory" :max="16 * 1024" :min="512" :step="512" class="grow"
                        name="memory" />
              </div>
            </AccordionContent>
          </AccordionPanel>
        </Accordion>
      </div>

      <Button class="w-full text-xl" @click="deploy">
        <div class="flex items-center gap-2">
          <MdIcon :i="mdiPlay" size="1lh" />
          Deploy
        </div>
      </Button>
    </Dialog>
  </div>
</template>

<style scoped>
.template-tiles {
  display: grid;
  gap: 1.25rem;
  grid-template-columns: repeat(auto-fill, minmax(26rem, 1fr));
}

.template-tile {
  margin-bottom: 0;
}
</style>