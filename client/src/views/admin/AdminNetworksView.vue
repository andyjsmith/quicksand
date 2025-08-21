<script lang="ts" setup>
import Card from "primevue/card";
import Column from "primevue/column";
import DataTable from "primevue/datatable";
import { onMounted, ref } from "vue";
import type { NetworkConfig } from "@/models/networks.ts";
import { api } from "@/api/api.ts";
import BooleanTag from "@/components/BooleanTag.vue";

const networkConfig = ref<NetworkConfig>();


onMounted(async () => {
  networkConfig.value = await api.networks.listAdmin();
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
          <Tag severity="secondary">{{ networkConfig.management.bridge || "Not set" }}</Tag>
        </div>
        <div class="input-group">
          <label for="management-ip">IP Address</label>
          <Tag severity="secondary">{{ networkConfig.management.ip || "Not set" }}</Tag>
        </div>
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
        <BooleanTag :value="networkConfig.isolated.enabled" true-label="Enabled" false-label="Disabled" />

        <h3>Internet</h3>
        <p>This network allows the VM to access the internet directly.</p>
        <BooleanTag :value="networkConfig.internet.enabled" true-label="Enabled" false-label="Disabled" />
        {{ networkConfig.internet.bridge }}
      </template>
    </Card>

    <Card>
      <template #title>Custom Networks</template>
      <template #content>
        <p>Additional custom egress networks. Each network should be available as a bridge in
          Proxmox. See the <a>documentation</a> for more information.</p>
        <DataTable v-if="networkConfig.custom.length > 2" :value="networkConfig.custom">
          <Column field="name" header="Name" />
          <Column field="bridge" header="Bridge" />
          <Column field="enabled" header="Enabled">
            <template #body="{ data }">
              <BooleanTag :value="data.enabled" />
            </template>
          </Column>
        </DataTable>
        <div v-else class="pt-4"><em>No custom networks are defined.</em></div>
      </template>
    </Card>
  </div>
  <ProgressSpinner v-else />
</template>