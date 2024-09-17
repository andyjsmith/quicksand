<script setup lang="ts">
import MdIcon from '@/components/MdIcon.vue';
import PageHeader from '@/components/PageHeader.vue';
import { complementaryTextColor, showError } from '@/helpers';
import type { Deployment, Error, TemplateSanitized } from '@/models';
import { mdiPencil, mdiPlay } from '@mdi/js';
import Button from 'primevue/button';
import Card from 'primevue/card';
import Dialog from 'primevue/dialog';
import Message from 'primevue/message';
import ProgressBar from 'primevue/progressbar';
import { computed, reactive, ref } from 'vue';
import { RouterLink, useRoute } from 'vue-router';

const route = useRoute();

const templateID = route.params.id;
const deploymentID = ref<number>();

const template = ref<TemplateSanitized>();
const textColor = computed(() => complementaryTextColor(template.value?.color));

const deploying = reactive({
	dialogVisible: false,
	completed: false,
	status: "Deploying...",
	successful: false,
	template: undefined as TemplateSanitized | undefined
})

let deployCheckInterval: number | undefined = undefined;

async function parseDeployResponse(resp: Response): Promise<number | false> {
	const respJSON = await resp.json();
	if (!resp.ok) {
		deploying.completed = true;
		deploying.successful = false;
		deploying.status = (respJSON as Error).error;
		clearInterval(deployCheckInterval);
		return false;
	}

	const deployment = (respJSON as Deployment);
	deploying.completed = deployment.completed;
	deploying.successful = deployment.successful;

	if (deploying.completed) {
		clearInterval(deployCheckInterval);
		return false;
	}

	deploymentID.value = deployment.id;
	return deployment.id;
}

async function deploy(template: TemplateSanitized) {
	deploying.template = template;
	deploying.completed = false;
	deploying.dialogVisible = true;

	const resp = await fetch(`/api/v1/templates/${template.id}/deploy`, { method: 'POST' });
	let id = await parseDeployResponse(resp);
	if (id) {
		deployCheckInterval = setInterval(async () => {
			const resp = await fetch(`/api/v1/deployments/${id}`);
			await parseDeployResponse(resp);
		}, 2000);
	}
}

async function getTemplates() {
	let resp = await fetch(`/api/v1/templates/${templateID}`);
	if (resp.ok) {
		template.value = await resp.json();
	} else {
		showError("Failed to get template", resp);
	}
}

getTemplates();

</script>

<template>
	<PageHeader title="Template" back-link="/templates" />

	<div v-if="template">
		<div class="rounded-lg p-6 text-center flex flex-col gap-5" :style="{ color: textColor, backgroundColor: '#' + template.color }">
			<div class="flex min-h-20 items-center gap-4 mx-auto">
				<div class="aspect-square max-h-14">
					<img :src="template.icon" class="min-h-full min-w-full h-full w-full" />
				</div>
				<h1 class="text-3xl font-medium">{{ template.name }}</h1>
			</div>
			<div>
				<Button class="text-2xl template-btn" severity="contrast" :style="{ color: '#' + template.color, backgroundColor: complementaryTextColor(template.color) }" @click="deploy(template)">
					<div class="flex items-center gap-2">
						<MdIcon :i="mdiPlay" /> Deploy
					</div>
				</Button>
				<RouterLink :to="`/templates/${template.id}/edit`" v-tooltip="'Edit template'">
					<Button class="text-2xl template-btn" severity="contrast" :style="{ backgroundColor: '#' + template.color, color: complementaryTextColor(template.color) }">
						<div class="flex items-center gap-2">
							<MdIcon :i="mdiPencil" />
						</div>
					</Button>
				</RouterLink>
			</div>
		</div>
		<div class="text-center p-4">

		</div>

		<Card class="mb-5">
			<template #title>Description</template>
			<template #content>
				<p>
					{{ template.description }}
				</p>
			</template>
		</Card>

		<Card class="mb-5">
			<template #title>Software</template>
			<template #content>
				<ul v-if="template.software" class="list-disc columns-1 sm:columns-2 lg:columns-3 list-outside pl-4">
					<li v-for="software in template.software" :key="software">
						{{ software }}
					</li>
				</ul>
				<p v-else>
					<em>Not specified</em>
				</p>
			</template>
		</Card>

		<Dialog v-model:visible="deploying.dialogVisible" modal header="Deploying Template">
			<div class="mb-4" v-if="deploying.completed && deploying.successful">Deployment of <strong>{{ deploying.template?.name }}</strong> succeeded</div>
			<div class="mb-4" v-else-if="deploying.completed && !deploying.successful">
				Deployment of <strong>{{ deploying.template?.name }}</strong> failed.
				<Message severity="error" :closable="false">{{ deploying.status }}</Message>
			</div>
			<div class="mb-4" v-else>Deploying a copy of <strong>{{ deploying.template?.name }}</strong></div>

			<ProgressBar v-if="!deploying.completed" mode="indeterminate"></ProgressBar>

			<div class="text-center">
				<Button v-if="deploying.completed && deploying.successful" label="Connect" type="button" @click="$router.push(`/deployments/${deploymentID || ''}`)" class="text-xl"></Button>
			</div>
		</Dialog>
	</div>
</template>

<style scoped>
.template-btn {
	border: none;
}

.template-btn:hover {
	opacity: 0.8;
}
</style>