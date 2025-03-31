<script setup lang="ts">
import InterfaceSelector from '@/components/InterfaceSelector.vue';
import MdIcon from '@/components/MdIcon.vue';
import type {ProxmoxInterface} from '@/models';
import {mdiClose} from '@mdi/js';
import Button from 'primevue/button';
import Card from 'primevue/card';
import Column from 'primevue/column';
import DataTable from 'primevue/datatable';
import InputText from 'primevue/inputtext';
import ToggleSwitch from 'primevue/toggleswitch';
import {useToast} from 'primevue/usetoast';
import {ref} from 'vue';
import {getInterfaces} from "@/api/networks.ts";

type NetworkConfig = {
  management: {
    bridge: string;
    ip: string;
  }
  isolated: {
    enabled: boolean;
  },
  internet: {
    enabled: boolean;
    bridge: string;
  },
  cloudflare: {
    enabled: boolean;
  },
  custom: [
    {
      name: string;
      enabled: boolean;
      bridge: string;
    }
  ]
}

const networkConfig = ref<NetworkConfig>({
  management: {
    bridge: "",
    ip: ""
  },
  isolated: {
    enabled: true,
  },
  internet: {
    enabled: true,
    bridge: "vmbr0"
  },
  cloudflare: {
    enabled: false,
  },
  custom: [
    {
      name: "custom",
      bridge: "vmbr0",
      enabled: false
    }
  ]
});

const availableInterfaces = ref<ProxmoxInterface[] | null>(null);

async function getBridgeInterfaces() {
  availableInterfaces.value = null;
  availableInterfaces.value = await getInterfaces();
}

function addNetwork() {
  networkConfig.value.custom.push({
    name: "",
    bridge: "",
    enabled: true
  })
}

getBridgeInterfaces();

const toast = useToast();
toast.add({
  severity: "success",
  summary: "Saved",
  detail: "Network configuration saved",
  life: 3000,
  closable: false
})

</script>

<template>
  <Card>
    <template #title>Management Network</template>
    <template #content>
      <p>The network that VMs will use to communicate with the controller. This includes remote desktop traffic (i.e.
        RDP) and Quicksand agent communications.</p>
      <div class="input-group">
        <label for="management-interface">Interface</label>
        <InterfaceSelector v-model="networkConfig.management.bridge" :options="availableInterfaces"
                           id="management-interface"/>
      </div>
      <div class="input-group">
        <label for="management-ip">IP Address</label>
        <InputText type="text" id="management-ip" v-model="networkConfig.management.ip"/>
      </div>
    </template>
    <template #footer>
      <Button label="Save"></Button>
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
        <ToggleSwitch v-model="networkConfig.isolated.enabled" aria-labelledby="isolated-switch"/>
        <span id="isolated-switch">{{ networkConfig.isolated.enabled ? "Enabled" : "Disabled" }}</span>
      </div>

      <h3>Internet</h3>
      <p>This network allows the VM to access the internet directly.</p>
      <div class="input-inline">
        <ToggleSwitch v-model="networkConfig.internet.enabled" aria-labelledby="internet-switch"/>
        <span id="internet-switch">{{ networkConfig.internet.enabled ? "Enabled" : "Disabled" }}</span>
      </div>
      <div class="input-group">
        <label for="internet-interface">Interface</label>
        <InterfaceSelector v-model="networkConfig.internet.bridge" :options="availableInterfaces"
                           id="internet-interface"/>
      </div>

      <h3>Cloudflare WARP</h3>
      <p>This network redirects all traffic through Cloudflare WARP. An account is required.</p>
      <div class="input-inline">
        <ToggleSwitch v-model="networkConfig.cloudflare.enabled" aria-labelledby="cloudflare-switch"/>
        <span id="cloudflare-switch">{{ networkConfig.cloudflare.enabled ? "Enabled" : "Disabled" }}</span>
      </div>
      <div class="input-group">
        <label for="cloudflare-token">Token</label>
        <InputText type="password" id="cloudflare-token"/>
      </div>
    </template>
    <template #footer>
      <Button label="Save"></Button>
    </template>
  </Card>

  <Card>
    <template #title>Custom Networks</template>
    <template #content>
      <p>You can specify additional custom egress networks here. Each network should be available as a bridge in
        Proxmox. See the <a>documentation</a> for more information.</p>
      <DataTable :value="networkConfig.custom" v-if="networkConfig.custom.length > 0">
        <Column field="name" header="Name">
          <template #body="{ data }">
            <InputText v-model="data.name" class="w-full" placeholder="Name"/>
          </template>
        </Column>
        <Column field="bridge" header="Bridge">
          <template #body="{ data }">
            <InterfaceSelector v-model="data.bridge" :options="availableInterfaces" class="w-full"/>
          </template>
        </Column>
        <Column field="enabled" header="Enabled">
          <template #body="{ data }">
            <ToggleSwitch v-model="data.enabled" aria-labelledby="custom-switch"/>
          </template>
        </Column>
        <Column header="Delete">
          <template #body="{ index }">
            <Button aria-label="Delete" severity="secondary" size="small"
                    @click="networkConfig.custom.splice(index, 1)">
              <MdIcon :i="mdiClose" size="16"/>
            </Button>
          </template>
        </Column>
      </DataTable>

      <Button label="Add" @click="addNetwork"></Button>
    </template>
    <template #footer>
      <Button label="Save"></Button>
    </template>
  </Card>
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