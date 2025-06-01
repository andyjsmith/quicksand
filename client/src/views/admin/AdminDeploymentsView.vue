<script lang="ts" setup>
import Button from "primevue/button";
import Card from "primevue/card";
import DataTable from "primevue/datatable";
import InputText from "primevue/inputtext";
import Select from "primevue/select";
import ToggleSwitch from "primevue/toggleswitch";
import { ref } from "vue";

const timeUnits = [
  "seconds",
  "minutes",
  "hours",
  "days",
  "weeks",
  "months"
];

const suspendTimeout = ref("0");
const suspendTimeoutEnabled = ref(false);
const suspendTimeoutUnit = ref("days");

const destroyTimeout = ref("0");
const destroyTimeoutEnabled = ref(false);
const destroyTimeoutUnit = ref("days");
</script>

<template>
  <Card>
    <template #title>Automatic Cleanup</template>
    <template #content>
      <div class="input-group">
        <label for="suspend-timeout">Suspend after</label>
        <div class="input-inline">
          <ToggleSwitch v-model="suspendTimeoutEnabled" aria-labelledby="suspend-switch" />
          <span id="suspend-switch">{{ suspendTimeoutEnabled ? "Enabled" : "Disabled" }}</span>
        </div>
        <div class="input-inline">
          <InputText id="suspend-timeout" v-model="suspendTimeout" :disabled="!suspendTimeoutEnabled" type="number" />
          <Select v-model="suspendTimeoutUnit" :disabled="!suspendTimeoutEnabled" :options="timeUnits" />
        </div>
      </div>

      <div class="input-group">
        <label for="destroy-timeout">Destroy after</label>
        <div class="input-inline">
          <ToggleSwitch v-model="destroyTimeoutEnabled" aria-labelledby="destroy-switch" />
          <span id="destroy-switch">{{ destroyTimeoutEnabled ? "Enabled" : "Disabled" }}</span>
        </div>
        <div class="input-inline">
          <InputText id="destroy-timeout" v-model="destroyTimeout" :disabled="!destroyTimeoutEnabled" type="number" />
          <Select v-model="destroyTimeoutUnit" :disabled="!destroyTimeoutEnabled" :options="timeUnits" />
        </div>
      </div>
    </template>
  </Card>

  <Card>
    <template #title>All Deployments</template>
    <template #content>
      <DataTable>
        <Column field="id" header="ID"></Column>
        <Column field="name" header="Name"></Column>
        <Column field="user_id" header="User"></Column>
        <Column field="created_at" header="Created"></Column>
        ...
      </DataTable>
    </template>
  </Card>

  <Card style="background-color: #ff000020; border-color: #ff000020;">
    <template #title>Danger Zone</template>
    <template #content>
      <Button label="Destroy all deployments" severity="danger" />
    </template>
  </Card>
</template>