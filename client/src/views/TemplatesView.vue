<script setup lang="ts">
import { deployTemplate, getTemplates } from "@/api/templates";
import PageHeader from "@/components/PageHeader.vue";
import type { Deployment, Networks, Template } from "@/models";
import { computed, onMounted, reactive, ref } from "vue";
import { mdiChip, mdiCloud, mdiInformation, mdiMemory, mdiPlay, mdiShield, mdiWeb } from "@mdi/js";
import MdIcon from "@/components/MdIcon.vue";
import Select from "primevue/select";
import Button from "primevue/button";
import ProgressBar from "primevue/progressbar";
import Dialog from "primevue/dialog";
import Message from "primevue/message";
import { getDeployment } from "@/api/deployments.ts";
import { getNetworks } from "@/api/networks.ts";

const allTemplates = ref<Template[] | null>(null);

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
const networks = ref<Networks | null>(null);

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
  if (networks.value.warp) {
    availableNetworks.push({ label: "Cloudflare WARP", value: "warp", icon: mdiCloud });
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

const deployAction = reactive({
  dialogVisible: false,
  message: "Deploying...",
  template: undefined as Template | undefined,
  network: null as NetworkOption | null,
  status: DeployStatus.NotDeployed
});

let deployCheckInterval: number | undefined = undefined;

async function parseDeployResponse(deployment: Deployment | null): Promise<number | false> {
  if (!deployment) {
    deployAction.status = DeployStatus.Failed;
    // deployAction.message = (respJSON as Error).error;
    clearInterval(deployCheckInterval);
    return false;
  }

  if (deployment.completed) {
    if (deployment.successful) {
      deployAction.status = DeployStatus.Deployed;
    } else {
      deployAction.status = DeployStatus.Failed;
    }

    clearInterval(deployCheckInterval);
    return false;
  }

  deploymentId.value = deployment.id;
  return deployment.id;
}

async function openDeployDialog(template: Template) {
  deployAction.dialogVisible = true;
  deployAction.template = template;
  deployAction.status = DeployStatus.NotDeployed;

  networks.value = null;
  networks.value = await getNetworks();
  if (networkOptions.value.length > 0) {
    deployAction.network = networkOptions.value[0];
  }
  deployAction.network = networkOptions.value[0];
}

async function deploy() {
  if (!deployAction || !deployAction.template || !deployAction.network) {
    return;
  }

  deployAction.status = DeployStatus.Deploying;

  const deployment = await deployTemplate(deployAction.template.id, deployAction.network.value);

  let id = await parseDeployResponse(deployment);
  if (id) {
    deployCheckInterval = setInterval(async () => {
      const deployment = await getDeployment(id);
      await parseDeployResponse(deployment);
    }, 2000);
  }
}
</script>

<template>
  <PageHeader title="Templates" v-model:search-value="searchValue" :search="true" />
  <div v-if="allTemplates === null">Loading...</div>
  <div v-else>
    <div class="flex gap-5 flex-wrap">
      <Card class="template-tile w-112" v-for="template in filteredTemplates" :key="template.id">
        <template #content>
          <div class="flex gap-4 items-center">
            <div class="h-20 aspect-square" v-if="template.icon">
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

      <Dialog v-model:visible="infoDialogVisible" maximizable modal :header="selectedTemplate?.name"
              :style="{ width: '50rem' }">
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
    </div>

    <div v-if="filteredTemplates.length === 0 && allTemplates.length > 0">No templates matched your search.</div>

    <div v-if="allTemplates.length === 0">No templates found.</div>


    <Dialog v-model:visible="deployAction.dialogVisible" modal :header="'Deploy ' + deployAction.template?.name"
            :draggable="false">
      <div v-if="deployAction.status === DeployStatus.NotDeployed">
        <div class="input-group mb-5">
          <label for="name">Name</label>
          <InputText type="text" placeholder="Optional" v-model="deployOptions.name" class="w-full" />
        </div>
        <div class="input-group mb-5">
          <label for="network">Network</label>
          <Select id="network" v-model="deployAction.network" :options="networkOptions" option-label="label"
                  v-if="deployAction.status === DeployStatus.NotDeployed" :loading="networks === null"
                  placeholder="Select a network" class="w-full">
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
                  <Slider v-model="deployOptions.cpus" name="cpuCount" :step="1" :min="1" :max="8" class="grow" />
                </div>

                <div class="flex justify-between gap-2 mb-2">
                  <label for="memory">Memory</label>
                  <div>{{ deployMemoryToGb }} GiB</div>
                </div>
                <div class="flex gap-4 mb-4 items-center">
                  <MdIcon :i="mdiChip" class="shrink" />
                  <Slider v-model="deployOptions.memory" name="memory" :step="512" :min="512" :max="16 * 1024"
                          class="grow" />
                </div>
              </AccordionContent>
            </AccordionPanel>
          </Accordion>
        </div>

        <Button @click="deploy" class="w-full text-xl">
          <div class="flex items-center gap-2">
            <MdIcon :i="mdiPlay" size="1lh" />
            Deploy
          </div>
        </Button>
      </div>

      <div v-if="deployAction.status === DeployStatus.Deploying">
        <div class="mb-4">Deploying a copy of <strong>{{ deployAction.template?.name }}</strong></div>
        <ProgressBar mode="indeterminate"></ProgressBar>
      </div>

      <div v-if="deployAction.status === DeployStatus.Deployed">
        <div class="mb-4">Deployment of <strong>{{ deployAction.template?.name }}</strong> succeeded</div>
        <div class="text-center">
          <Button v-if="deployAction.status === DeployStatus.Deployed" label="Connect" type="button"
                  @click="$router.push(`/deployments/${deploymentId || ''}`)" class="text-xl"></Button>
        </div>
      </div>

      <div v-if="deployAction.status === DeployStatus.Failed">
        Deployment of <strong>{{ deployAction.template?.name }}</strong> failed.
        <Message severity="error" :closable="false">{{ deployAction.message }}</Message>
      </div>
    </Dialog>
  </div>
</template>

<style scoped>
.deployments-toast {
  border: 1px solid var(--p-menu-border-color);
}
</style>