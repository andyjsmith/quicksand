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

  <div class="settings-sections">
    <Card class="settings-card">
      <template #title>Profile</template>
      <template #content>
        <div class="flex flex-col gap-2 items-start">
          <label for="setting-name">Your Name</label>
          <InputText id="setting-name" class="w-full max-w-sm" type="text" placeholder="Your name" />
        </div>
      </template>
    </Card>

    <Card class="settings-card">
      <template #title>Appearance</template>
      <template #content>
        <label class="block mb-3">Color Theme</label>
        <div class="flex flex-wrap gap-3">
          <label
            v-for="option in [
              { value: 'system', label: 'System' },
              { value: 'light', label: 'Light' },
              { value: 'dark', label: 'Dark' }
            ]" :key="option.value" :class="{ 'is-selected': userPreferences.theme === option.value }"
            class="theme-option">
            <RadioButton v-model="userPreferences.theme" :input-id="`setting-theme-${option.value}`" :value="option.value" />
            {{ option.label }}
          </label>
        </div>
      </template>
    </Card>

    <Card class="settings-card">
      <template #title>Connections</template>
      <template #content>
        <div class="flex flex-col gap-4">
          <div class="setting-row">
            <ToggleSwitch v-model="userPreferences.autoConnect" input-id="setting-auto-connect" />
            <label for="setting-auto-connect">Automatically connect to VM after deployment</label>
          </div>
          <div class="setting-row">
            <ToggleSwitch v-model="userPreferences.connectNewTab" input-id="setting-connect-new-tab" />
            <label for="setting-connect-new-tab">Connect to VM in a new tab</label>
          </div>
        </div>
      </template>
    </Card>
  </div>
</template>

<style scoped>
.settings-sections {
  display: flex;
  flex-direction: column;
  max-width: 42rem;
}

.settings-card {
  margin-bottom: 1.5rem;
}

.theme-option {
  display: flex;
  align-items: center;
  gap: 0.6rem;
  padding: 0.6rem 1rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.6rem;
  cursor: pointer;
  transition: background-color 0.15s, border-color 0.15s;
}

.theme-option:hover {
  background-color: var(--p-highlight-background);
}

.theme-option.is-selected {
  border-color: color-mix(in srgb, var(--p-primary-color), transparent 55%);
  background-color: var(--p-highlight-background);
}

.setting-row {
  display: flex;
  align-items: center;
  gap: 0.75rem;
}

.setting-row label {
  cursor: pointer;
}
</style>
