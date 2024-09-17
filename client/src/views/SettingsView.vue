<script setup lang="ts">
import PageHeader from '@/components/PageHeader.vue';
import InputText from 'primevue/inputtext';
import RadioButton from 'primevue/radiobutton';
import ToggleSwitch from 'primevue/toggleswitch';
import { ref } from 'vue';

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
		<InputText type="text" id="setting-name" />
	</div>

	<label>Color Theme</label>
	<div class="flex flex-wrap gap-4">
		<div class="flex items-center">
			<RadioButton v-model="userPreferences.theme" inputId="setting-theme-system" value="system" />
			<label for="setting-theme-system" class="ml-2">System</label>
		</div>
		<div class="flex items-center">
			<RadioButton v-model="userPreferences.theme" inputId="setting-theme-light" value="light" />
			<label for="setting-theme-light" class="ml-2">Light</label>
		</div>
		<div class="flex items-center">
			<RadioButton v-model="userPreferences.theme" inputId="setting-theme-dark" value="dark" />
			<label for="setting-theme-dark" class="ml-2">Dark</label>
		</div>
	</div>

	<h2 class="text-xl">Connections</h2>
	<div class="flex items-center">
		<ToggleSwitch v-model="userPreferences.autoConnect" inputId="setting-auto-connect" />
		<label for="setting-auto-connect" class="ml-2">Automatically connect to VM after deployment</label>
	</div>
	<div class="flex items-center">
		<ToggleSwitch v-model="userPreferences.connectNewTab" inputId="setting-connect-new-tab" />
		<label for="setting-connect-new-tab" class="ml-2">Connect to VM in a new tab</label>
	</div>

</template>
