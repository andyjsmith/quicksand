<script setup lang="ts">
import { getTemplateAdmin } from '@/api/templates';
import MdIcon from '@/components/MdIcon.vue';
import TemplateTile from '@/components/TemplateTile.vue';
import TooltipChip from '@/components/TooltipChip.vue';
import { showError } from '@/helpers';
import type { TemplateAdmin } from '@/models';
import { globalMessage } from '@/store';
import { mdiClose, mdiPlus } from '@mdi/js';
import Button from 'primevue/button';
import Card from 'primevue/card';
import ColorPicker from 'primevue/colorpicker';
import InputText from 'primevue/inputtext';
import Textarea from 'primevue/textarea';
import ToggleSwitch from 'primevue/toggleswitch';
import { nextTick, onMounted, ref } from 'vue';
import { useRoute, useRouter } from 'vue-router';


const template = ref<TemplateAdmin | null>(null);

const route = useRoute();
const router = useRouter();

const templateId = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id;

const addSoftware = () => {
	template.value?.software.push('');
	nextTick(() => {
		let newElement = document.querySelector("#software-list > .software-item:last-of-type .p-inputtext");
		if (newElement) {
			(newElement as HTMLInputElement).focus();
		}
	});
};

async function saveTemplate(e: Event) {
	e.preventDefault();
	const resp = await fetch(`/api/v1/admin/templates/${templateId}`, { method: 'PUT', body: JSON.stringify(template.value) });
	if (!resp.ok) {
		showError("Failed to save template", resp);
		window.scrollTo(0, 0);
	} else {
		await router.push(`/templates/${templateId}`);
		globalMessage.value = { severity: 'success', message: 'Template saved' };
	}
}

onMounted(async () => {
	template.value = await getTemplateAdmin(templateId);
});

</script>

<template>
	<div v-if="template" class="form">
		<Card>
			<template #title>Template Info</template>
			<template #content>
				<div class="mb-4 opacity-70">ID: {{ template.id }}</div>
				<div class="field">
					<label for="name">Status</label>
					<div class="flex items-center gap-2">
						<ToggleSwitch v-model="template.enabled" />
						<span v-if="template.enabled">Enabled</span>
						<span v-else>Disabled</span>
					</div>
				</div>
				<div class="field">
					<label for="name">Name</label>
					<InputText type="text" v-model="template.name" id="name" />
				</div>
				<div class="field">
					<label for="description">Description</label>
					<Textarea v-model="template.description" id="description" rows="5" />
				</div>
				<div class="field">
					<label for="software">Software
						<TooltipChip text="List software present on the VM. It is recommended to add version numbers as well." />
					</label>
					<div id="software-list">
						<div v-for="(_, i) in template.software" :key="i" class="software-item">
							<div class="flex items-center gap-2">
								<InputText type="text" v-model="template.software[i]" @keypress.enter="addSoftware" />
								<Button aria-label="Delete" severity="secondary" size="small" @click="template.software.splice(i, 1)">
									<MdIcon :i="mdiClose" size="16" />
								</Button>
							</div>
						</div>
						<Button aria-label="Add" size="small" @click="template.software.push('')">
							<MdIcon :i="mdiPlus" size="16" />
						</Button>
					</div>
				</div>
			</template>
		</Card>

		<Card>
			<template #title>Template Design</template>
			<template #content>
				<TemplateTile :template="template" :preview="true" />
				<div class="field">
					<label for="icon">Icon</label>
					<InputText v-model="template.icon" id="icon" />
				</div>
				<div class="field">
					<label for="color">Color</label>
					<ColorPicker v-model="template.color" inline id="color" format="hex" />
					<InputText v-model="template.color" id="color" maxlength="6" />
				</div>
			</template>
		</Card>

		<Card>
			<template #title>VM Configuration</template>
			<template #content>
				<h2 class="text-2xl"></h2>
				<div class="field">
					<label for="vmid">
						VMID
						<TooltipChip text="The VMID of the template in Proxmox, e.g. 101" />
					</label>
					<InputText type="text" v-model="template.vmid" id="vmid" />
				</div>
				<div class="field">
					<label for="username">Username
						<TooltipChip text="Username for the user on the VM" />
					</label>
					<InputText type="text" v-model="template.username" id="username" />
				</div>
				<div class="field">
					<label for="password">Password
						<TooltipChip text="Password for the user on the VM. Note that this will be stored in plaintext and may be accessible by the user." />
					</label>
					<InputText type="password" v-model="template.password" id="password" />
				</div>
				<div class="field">
					<label for="iface">Interface Name
						<TooltipChip text="Name of the network interface on the VM used to connect, e.g. 'eth0' on Linux or 'Ethernet' on Windows" />
					</label>
					<InputText type="text" v-model="template.iface" id="iface" />
				</div>
			</template>
		</Card>

		<Button type="submit" value="Save" @click="saveTemplate" label="Save" severity="success" size="large" />
	</div>
</template>

<style>
.form .field {
	display: flex;
	flex-direction: column;
	gap: 0.3rem;
	margin-bottom: 1rem;
}

.form .field:last-child {
	margin-bottom: 0;
}

.form .field>label {
	display: flex;
	gap: 0.25rem;
}

#software-list {
	display: flex;
	flex-direction: column;
	gap: 0.5rem;
	align-items: flex-start;
}
</style>