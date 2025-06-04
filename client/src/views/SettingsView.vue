<script lang="ts" setup>
import PageHeader from "@/components/PageHeader.vue";
import InputText from "primevue/inputtext";
import RadioButton from "primevue/radiobutton";
import ToggleSwitch from "primevue/toggleswitch";
import { ref } from "vue";

type Preferences = {
  theme: string,
  autoConnect: boolean,
  connectNewTab: boolean
}

const userPreferences = ref<Preferences>({
  theme: "system",
  autoConnect: false,
  connectNewTab: false
});

</script>

<template>
  <PageHeader title="Settings" />

  <div class="flex flex-col gap-2 items-start">
    <label for="setting-name">Your Name</label>
    <InputText id="setting-name" type="text" />
  </div>

  <label>Color Theme</label>
  <div class="flex flex-wrap gap-4">
    <div class="flex items-center">
      <RadioButton v-model="userPreferences.theme" input-id="setting-theme-system" value="system" />
      <label class="ml-2" for="setting-theme-system">System</label>
    </div>
    <div class="flex items-center">
      <RadioButton v-model="userPreferences.theme" input-id="setting-theme-light" value="light" />
      <label class="ml-2" for="setting-theme-light">Light</label>
    </div>
    <div class="flex items-center">
      <RadioButton v-model="userPreferences.theme" input-id="setting-theme-dark" value="dark" />
      <label class="ml-2" for="setting-theme-dark">Dark</label>
    </div>
  </div>

  <h2 class="text-xl">Connections</h2>
  <div class="flex items-center">
    <ToggleSwitch v-model="userPreferences.autoConnect" input-id="setting-auto-connect" />
    <label class="ml-2" for="setting-auto-connect">Automatically connect to VM after deployment</label>
  </div>
  <div class="flex items-center">
    <ToggleSwitch v-model="userPreferences.connectNewTab" input-id="setting-connect-new-tab" />
    <label class="ml-2" for="setting-connect-new-tab">Connect to VM in a new tab</label>
  </div>

</template>
