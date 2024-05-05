<script setup lang="ts">
import PageHeader from '@/components/PageHeader.vue';
import { showError } from '@/helpers';
import type { Deployment } from '@/models';
import Button from 'primevue/button';
import { onMounted, ref } from 'vue';

const deployments = ref<Deployment[]>([]);

onMounted(async () => {
	await getDeployments();
});

async function getDeployments() {
	let resp = await fetch('/api/v1/deployments');
	if (!resp.ok) {
		showError("Failed to get deployments", resp);
		return;
	}

	deployments.value = await resp.json();
}

async function destroy(deployment: Deployment) {
	console.log(deployment);
	let resp = await fetch(`/api/v1/deployments/${deployment.id}`, { method: 'DELETE' });
	if (!resp.ok) {
		showError("Failed to destroy deployment", resp);
		return;
	}

	getDeployments();
}
</script>

<template>
	<PageHeader title="Deployments" :search="true" />

	<div class="flex gap-5">
		<div v-if="deployments.length === 0">You don't have any deployments. <RouterLink to="/templates">Deploy a template</RouterLink>.
		</div>
		<div v-for="deployment in deployments" :key="deployment.id">
			<div>ID: {{ deployment.id }}</div>
			<div>Template: {{ deployment.template_id }}</div>
			<div>Completed: {{ deployment.completed }}</div>
			<div>Successful: {{ deployment.successful }}</div>
			<div>Created: {{ deployment.created_at }}</div>
			<div>User: {{ deployment.user_id }}</div>
			<Button label="Destroy" severity="danger" @click="destroy(deployment)"></Button>
		</div>
	</div>
</template>
