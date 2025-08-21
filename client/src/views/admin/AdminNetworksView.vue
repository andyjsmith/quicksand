<script lang="ts" setup>
import InterfaceSelector from "@/components/InterfaceSelector.vue";
import MdIcon from "@/components/MdIcon.vue";
import type { ProxmoxInterface } from "@/models";
import { mdiClose } from "@mdi/js";
import Button from "primevue/button";
import Card from "primevue/card";
import Column from "primevue/column";
import DataTable from "primevue/datatable";
import InputText from "primevue/inputtext";
import ToggleSwitch from "primevue/toggleswitch";
import { useToast } from "primevue/usetoast";
import { onMounted, ref, toRaw } from "vue";
import type { NetworkConfig } from "@/models/networks.ts";
import { api } from "@/api/api.ts";

const toast = useToast();

const networkConfigOriginal = ref<NetworkConfig>();
const networkConfig = ref<NetworkConfig>();

const availableInterfaces = ref<ProxmoxInterface[]>();

async function getBridgeInterfaces() {
  availableInterfaces.value = undefined;
  availableInterfaces.value = await api.networks.listInterfaces("any_bridge");
}

function addNetwork() {
  if (!networkConfig.value) return;
  networkConfig.value.custom.push({
    name: "",
    bridge: "",
    enabled: true
  });
}

async function updateManagementNetwork() {
  if (!networkConfig.value || !networkConfigOriginal.value) return;
  networkConfigOriginal.value.management = networkConfig.value.management;
  await updateNetworks();
}

async function updateNetworks() {
  if (!networkConfig.value || !networkConfigOriginal.value) return;
  try {
    await api.networks.update(networkConfigOriginal.value);
    toast.add({ severity: "success", summary: "Saved", detail: "Network network updated", life: 3000 });
  } catch (e) {
    toast.add({ severity: "error", summary: "Error", detail: (e as Error)?.message, life: 3000});
  }
}

async function updateEgressNetworks() {
  if (!networkConfig.value || !networkConfigOriginal.value) return;
  networkConfigOriginal.value.internet = networkConfig.value.internet;
  networkConfigOriginal.value.isolated = networkConfig.value.isolated;
  await updateNetworks();
}

async function updateCustomNetworks() {
  if (!networkConfig.value || !networkConfigOriginal.value) return;
  networkConfigOriginal.value.custom = networkConfig.value.custom;
  await updateNetworks();
}

onMounted(async () => {
  networkConfigOriginal.value = await api.networks.listAdmin();
  networkConfig.value = structuredClone(toRaw(networkConfigOriginal.value));
  await getBridgeInterfaces();
});

</script>

<template>
  <div v-if="networkConfig">
    <Card>
      <template #title>Management Network</template>
      <template #content>
        <p>The network that VMs will use to communicate with the controller. This includes remote desktop traffic (i.e.
          RDP) and Quicksand agent communications.</p>
        <div class="input-group">
          <label for="management-interface">Interface</label>
          <InterfaceSelector
            id="management-interface" v-model="networkConfig.management.bridge"
            :options="availableInterfaces" />
        </div>
        <div class="input-group">
          <label for="management-ip">IP Address</label>
          <InputText id="management-ip" v-model="networkConfig.management.ip" type="text" />
        </div>
      </template>
      <template #footer>
        <Button label="Save" @click="updateManagementNetwork" />
      </template>
    </Card>

    <Card>
      <template #title>Egress Networks</template>
      <template #content>
        <p>These networks are where regular (non-management) traffic will egress from deployed VMs.</p>
        <p>Each enabled network will be available as an option when deploying a template. Disabling a network will not
          remove it from any existing deployments.</p>

        <h3>Isolated</h3>
        <p>This network only allows the VM to communicate with the controller. In most cases, there should be no need to
          disable this option.</p>
        <div class="input-inline">
          <ToggleSwitch v-model="networkConfig.isolated.enabled" aria-labelledby="isolated-switch" />
          <span id="isolated-switch">{{ networkConfig.isolated.enabled ? "Enabled" : "Disabled" }}</span>
        </div>

        <h3>Internet</h3>
        <p>This network allows the VM to access the internet directly.</p>
        <div class="input-inline">
          <ToggleSwitch v-model="networkConfig.internet.enabled" aria-labelledby="internet-switch" />
          <span id="internet-switch">{{ networkConfig.internet.enabled ? "Enabled" : "Disabled" }}</span>
        </div>
        <div class="input-group">
          <label for="internet-interface">Interface</label>
          <InterfaceSelector
            id="internet-interface" v-model="networkConfig.internet.bridge"
            :options="availableInterfaces" />
        </div>
      </template>
      <template #footer>
        <Button label="Save" @click="updateEgressNetworks"></Button>
      </template>
    </Card>

    <Card>
      <template #title>Custom Networks</template>
      <template #content>
        <p>You can specify additional custom egress networks here. Each network should be available as a bridge in
          Proxmox. See the <a>documentation</a> for more information.</p>
        <DataTable v-if="networkConfig.custom.length > 0" :value="networkConfig.custom">
          <Column field="name" header="Name">
            <template #body="{ data }">
              <InputText v-model="data.name" class="w-full" placeholder="Name" />
            </template>
          </Column>
          <Column field="bridge" header="Bridge">
            <template #body="{ data }">
              <InterfaceSelector v-model="data.bridge" :options="availableInterfaces" class="w-full" />
            </template>
          </Column>
          <Column field="enabled" header="Enabled">
            <template #body="{ data }">
              <ToggleSwitch v-model="data.enabled" aria-labelledby="custom-switch" />
            </template>
          </Column>
          <Column header="Delete">
            <template #body="{ index }">
              <Button
                aria-label="Delete" severity="secondary" size="small"
                @click="networkConfig.custom.splice(index, 1)">
                <MdIcon :i="mdiClose" size="16" />
              </Button>
            </template>
          </Column>
        </DataTable>

        <Button label="Add" @click="addNetwork"></Button>
      </template>
      <template #footer>
        <Button label="Save" @click="updateCustomNetworks"></Button>
      </template>
    </Card>
  </div>
  <ProgressSpinner v-else />
</template>

<style scoped>
.network-table {
  width: 100%;
  border: 1px solid var(--p-menu-border-color);
  border-collapse: collapse;

  & td,
  th {
    border: 1px solid var(--p-menu-border-color);
    padding: 0.5rem;
  }
}
</style>