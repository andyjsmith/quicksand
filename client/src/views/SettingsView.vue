<script setup lang="ts">
import PageHeader from '@/components/PageHeader.vue';
import Dropdown from 'primevue/dropdown';
import InputText from 'primevue/inputtext';
import { ref } from 'vue';

let landingPageOptions = [
	{
		name: "Home (default)",
		value: "home"
	},
	{
		name: "Virtual Machines",
		value: "virtualMachines"
	},
	{
		name: "Templates",
		value: "templates"
	}
]

type Preferences = {
	landingPage: string
}

const userPreferences = ref<Preferences>({
	landingPage: "home"
});

</script>

<template>
	<PageHeader title="Settings" />

	<div class="flex flex-col gap-2 items-start">
		<label for="setting-name">Your Name</label>
		<InputText type="text" id="setting-name" />
	</div>

	<!-- Does this even make sense? Not really, cause / is going to homepage no matter what. -->
	<div class="flex flex-col gap-2 items-start">
		<label for="setting-landing-page">Landing Page</label>
		<Dropdown v-model="userPreferences.landingPage" :options="landingPageOptions" optionLabel="name" optionValue="value" id="setting-landing-page" />
	</div>


</template>
