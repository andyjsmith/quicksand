<script setup lang="ts">
import InputText from 'primevue/inputtext';
import ToggleSwitch from 'primevue/toggleswitch';
import { ref } from 'vue';

type NetworkConfig = {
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
			enabled: false,
			bridge: "vmbr0"
		}
	]
});

</script>

<template>
	<p>Manage network settings and which network options are available for VMs to use.</p>
	<p>Disabling a network will not remove it from any existing deployments.</p>

	<h2>Isolated</h2>
	<p>This network only allows the VM to communicate with the controller. In most cases, there should be no need to disable this option.</p>
	<div class="flex items-center gap-2">
		<ToggleSwitch v-model="networkConfig.isolated.enabled" aria-labelledby="isolated-switch" />
		<span id="isolated-switch">{{ networkConfig.isolated.enabled ? "Enabled" : "Disabled" }}</span>
	</div>
	<h2>Internet</h2>
	<p>This network allows the VM to access the internet directly.</p>
	<div class="flex items-center gap-2">
		<ToggleSwitch v-model="networkConfig.internet.enabled" aria-labelledby="internet-switch" />
		<span id="internet-switch">{{ networkConfig.internet.enabled ? "Enabled" : "Disabled" }}</span>
	</div>
	<div class="flex flex-col gap-2">
		<label for="internet-bridge">Bridge</label>
		<InputText id="internet-bridge" placeholder="e.g. vmbr0" />
	</div>


	<h2>Cloudflare WARP</h2>
	<p>This network redirects all traffic through Cloudflare WARP. An account is required.</p>
	<div class="flex items-center gap-2">
		<ToggleSwitch v-model="networkConfig.cloudflare.enabled" aria-labelledby="cloudflare-switch" />
		<span id="cloudflare-switch">{{ networkConfig.cloudflare.enabled ? "Enabled" : "Disabled" }}</span>
	</div>
	<InputText type="password" />

	<h2>Custom Networks</h2>
	<p>You can specify additional custom networks here. Each network should be available as a bridge in Proxmox. See the <a>documentation</a> for more information.</p>
</template>

<style></style>