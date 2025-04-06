<script setup lang="ts">
import { getNetworks } from "@/api/networks";
import { deployTemplate, getTemplate } from "@/api/templates";
import MdIcon from "@/components/MdIcon.vue";
import PageHeader from "@/components/PageHeader.vue";
import { complementaryTextColor } from "@/helpers";
import type { Deployment, Networks, Template } from "@/models";
import { mdiChip, mdiCloud, mdiCpu64Bit, mdiMemory, mdiPlay, mdiShield, mdiWeb } from "@mdi/js";
import Button from "primevue/button";
import Card from "primevue/card";
import Dialog from "primevue/dialog";
import Message from "primevue/message";
import ProgressBar from "primevue/progressbar";
import Select from "primevue/select";
import { computed, onMounted, reactive, ref } from "vue";
import { useRoute } from "vue-router";
import { getDeployment } from "@/api/deployments.ts";

const route = useRoute();

const templateId = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id;
const deploymentId = ref<number>();

const template = ref<Template | null>(null);
const networks = ref<Networks | null>(null);
const textColor = computed(() => complementaryTextColor(template.value?.color));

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
  memory: 4096,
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

function openDeployDialog(template: Template) {
  deployAction.dialogVisible = true;
  deployAction.template = template;
  deployAction.status = DeployStatus.NotDeployed;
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

onMounted(async () => {
  template.value = await getTemplate(templateId);
  networks.value = await getNetworks();
  if (networkOptions.value.length > 0) {
    deployAction.network = networkOptions.value[0];
  }
  deployAction.network = networkOptions.value[0];
});

</script>

<template>
  <PageHeader title="Template" back-link="/templates" />

  <div v-if="template">
    <div class="rounded-lg p-6 text-center flex flex-col gap-5"
         :style="{ color: textColor, backgroundColor: '#' + template.color }">
      <div class="flex min-h-20 items-center gap-4 mx-auto">
        <div class="aspect-square max-h-14">
          <img :src="template.icon" class="min-h-full min-w-full h-full w-full" />
        </div>
        <h1 class="text-3xl font-medium">{{ template.name }}</h1>
      </div>
      <div>
        <Button class="text-2xl template-btn" severity="contrast"
                :style="{ color: '#' + template.color, backgroundColor: complementaryTextColor(template.color) }"
                @click="openDeployDialog(template)">
          <div class="flex items-center gap-2">
            <MdIcon :i="mdiPlay" />
            Deploy
          </div>
        </Button>
      </div>
    </div>
    <div class="text-center p-4">

    </div>

    <Card class="mb-5">
      <template #title>Description</template>
      <template #content>
        <p>
          {{ template.description }}
        </p>
      </template>
    </Card>

    <Card class="mb-5">
      <template #title>Software</template>
      <template #content>
        <ul v-if="template.software" class="list-disc columns-1 sm:columns-2 lg:columns-3 list-outside pl-4">
          <li v-for="software in template.software" :key="software">
            {{ software }}
          </li>
        </ul>
        <p v-else>
          <em>Not specified</em>
        </p>
      </template>
    </Card>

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
                  v-if="deployAction.status === DeployStatus.NotDeployed" placeholder="Select a network" class="w-full">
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
                  <div>{{deployOptions.cpus}} vCPU</div>
                </div>
                <div class="flex gap-4 mb-4 items-center">
                  <MdIcon :i="mdiMemory" class="shrink" />
                  <Slider v-model="deployOptions.cpus" name="cpuCount" :step="1" :min="1" :max="8" class="grow" />
                </div>

                <div class="flex justify-between gap-2 mb-2">
                  <label for="memory">Memory</label>
                  <div>{{deployMemoryToGb}} GiB</div>
                </div>
                <div class="flex gap-4 mb-4 items-center">
                  <MdIcon :i="mdiChip" class="shrink" />
                  <Slider v-model="deployOptions.memory" name="memory" :step="512" :min="512" :max="16 * 1024" class="grow" />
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
.template-btn {
  border: none;
}

.template-btn:hover {
  opacity: 0.8;
}
</style>