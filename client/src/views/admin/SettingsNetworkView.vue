<script setup lang="ts">
import InputText from 'primevue/inputtext';
import Select from 'primevue/select';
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

type ProxmoxInterface = {
	iface: string
	type: string
	active: boolean
	comments: string
}

const availableInterfaces = ref<ProxmoxInterface[] | null>(null);

async function getBridgeInterfaces() {
	availableInterfaces.value = null;
	const response = await fetch("/api/v1/admin/networks/interfaces?type=bridge");
	availableInterfaces.value = await response.json();
}

getBridgeInterfaces();

</script>

<template>
	<p>Manage network settings and which network options are available for VMs to use.</p>
	<p>Disabling a network will not remove it from any existing deployments.</p>

	<h2>Isolated</h2>
	<p>This network only allows the VM to communicate with the controller. In most cases, there should be no need to disable this option.</p>
	<div class="input-inline">
		<ToggleSwitch v-model="networkConfig.isolated.enabled" aria-labelledby="isolated-switch" />
		<span id="isolated-switch">{{ networkConfig.isolated.enabled ? "Enabled" : "Disabled" }}</span>
	</div>

	<h2>Internet</h2>
	<p>This network allows the VM to access the internet directly.</p>
	<div class="input-inline">
		<ToggleSwitch v-model="networkConfig.internet.enabled" aria-labelledby="internet-switch" />
		<span id="internet-switch">{{ networkConfig.internet.enabled ? "Enabled" : "Disabled" }}</span>
	</div>
	<div class="input-group">
		<label for="internet-interface">Interface</label>
		<Select id="internet-interface" v-model="networkConfig.internet.bridge" :options="availableInterfaces" option-label="iface" option-value="iface" placeholder="Select an interface" editable :loading="availableInterfaces === null" empty-message="No interfaces found" />
	</div>


	<h2>Cloudflare WARP</h2>
	<p>This network redirects all traffic through Cloudflare WARP. An account is required.</p>
	<div class="input-inline">
		<ToggleSwitch v-model="networkConfig.cloudflare.enabled" aria-labelledby="cloudflare-switch" />
		<span id="cloudflare-switch">{{ networkConfig.cloudflare.enabled ? "Enabled" : "Disabled" }}</span>
	</div>
	<div class="input-group">
		<label for="cloudflare-token">Token</label>
		<InputText type="password" id="cloudflare-token" />
	</div>

	<h2>Custom Networks</h2>
	<p>You can specify additional custom networks here. Each network should be available as a bridge in Proxmox. See the <a>documentation</a> for more information.</p>
</template>

<style>
.input-group {
	margin-top: 1rem;
	display: flex;
	flex-direction: column;
	gap: 0.5rem;
	align-items: start;
}

.input-inline {
	display: flex;
	align-items: center;
	gap: 0.75rem;
	margin-top: 1rem;
}
</style>