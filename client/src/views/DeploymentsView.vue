<script setup lang="ts">
import MdIcon from '@/components/MdIcon.vue';
import PageHeader from '@/components/PageHeader.vue';
import { showError } from '@/helpers';
import type { Deployment } from '@/models';
import { mdiTrashCanOutline } from '@mdi/js';
import Button from 'primevue/button';
import Card from 'primevue/card';
import Skeleton from 'primevue/skeleton';
import { useConfirm } from "primevue/useconfirm";
import { onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';

const confirm = useConfirm();

const deployments = ref<Deployment[]>();

onMounted(async () => {
	await getDeployments();
});

/**
 * Converts a time delta in milliseconds to a human-readable string.
 * 
 * @param {number} milliseconds - The time delta in milliseconds. Negative values
 *                                represent future times, while positive values
 *                                represent past times.
 * @returns {string} A human-readable string representing the time delta.
 */
function timeAgo(milliseconds: number) {
	// Define the time units in milliseconds
	const units = [
		{ name: 'year', ms: 365 * 24 * 60 * 60 * 1000 },
		{ name: 'month', ms: 30 * 24 * 60 * 60 * 1000 },
		{ name: 'week', ms: 7 * 24 * 60 * 60 * 1000 },
		{ name: 'day', ms: 24 * 60 * 60 * 1000 },
		{ name: 'hour', ms: 60 * 60 * 1000 },
		{ name: 'minute', ms: 60 * 1000 },
		{ name: 'second', ms: 1000 },
	];

	// Determine the absolute value of milliseconds to handle negative values
	const absMs = Math.abs(milliseconds);

	// If within 10 seconds, return "just now"
	if (absMs < 10000) {
		return milliseconds < 0 ? 'in a few seconds' : 'just now';
	}

	// Find the appropriate time unit
	for (const unit of units) {
		const count = Math.floor(absMs / unit.ms);
		if (count >= 1) {
			const unitName = count === 1 ? unit.name : unit.name + 's';
			return milliseconds < 0 ? `in ${count} ${unitName}` : `${count} ${unitName} ago`;
		}
	}
}

function deploymentStatusString(deployment: Deployment) {
	if (deployment.completed && deployment.successful) {
		return "Running";
	} else if (deployment.completed && !deployment.successful) {
		return "Failed";
	} else if (!deployment.completed) {
		return "Deploying";
	}
}

async function getDeployments() {
	let resp = await fetch('/api/v1/deployments');
	if (!resp.ok) {
		showError("Failed to get deployments", resp);
		return;
	}

	deployments.value = await resp.json();
}

async function destroy(event: MouseEvent, deployment: Deployment) {
	confirm.require({
		target: event.currentTarget as HTMLElement,
		message: 'Are you sure you want to destroy this deployment?',
		rejectProps: {
			label: 'Cancel',
			severity: 'secondary',
			outlined: true
		},
		acceptProps: {
			label: 'Destroy',
			severity: 'danger',
		},
		accept: async () => {
			let resp = await fetch(`/api/v1/deployments/${deployment.id}`, { method: 'DELETE' });
			if (!resp.ok) {
				showError("Failed to destroy deployment", resp);
				return;
			}

			getDeployments();
		}
	});
}
</script>

<template>
	<PageHeader title="Deployments" :search="true" />

	<div class="flex gap-5 flex-wrap">
		<Skeleton v-if="!deployments" width="10rem" height="4rem" />
		<div v-else-if="deployments.length === 0">You don't have any deployments. <RouterLink to="/templates">Deploy a template</RouterLink>.</div>
		<Card v-else v-for="deployment in deployments" :key="deployment.id" class="w-80">
			<template #title>
				<RouterLink :to="`/templates/${deployment.template_id}`" v-tooltip="'Go to template'">{{ deployment.template_name || "[Unknown]" }}</RouterLink>
			</template>
			<template #subtitle>{{ deploymentStatusString(deployment) }}</template>
			<template #content>
				<div v-tooltip.top="(new Date(deployment.created_at)).toLocaleString()">Created {{ timeAgo((new Date()).getTime() - (new Date(deployment.created_at)).getTime()) }}</div>
				<div>ID: {{ deployment.id }}</div>
			</template>
			<template #footer>
				<div class="flex gap-3 mt-1">
					<RouterLink :to="`/deployments/${deployment.id}`" class="w-full">
						<Button label="Connect" class="w-full"></Button>
					</RouterLink>
					<Button label="Destroy" severity="danger" @click="destroy($event, deployment)" text>
						<MdIcon :i="mdiTrashCanOutline" width="2em" height="100%" class="py-0" />
					</Button>
				</div>
			</template>
		</Card>
	</div>
</template>
