<script setup lang="ts">
import { deleteDeployment, getDeployments } from '@/api/deployments';
import MdIcon from '@/components/MdIcon.vue';
import PageHeader from '@/components/PageHeader.vue';
import { timeAgo } from '@/helpers';
import type { Deployment } from '@/models';
import { mdiPause, mdiRefresh, mdiStop, mdiTrashCanOutline } from '@mdi/js';
import Button from 'primevue/button';
import Skeleton from 'primevue/skeleton';
import { useConfirm } from "primevue/useconfirm";
import { onMounted, ref } from 'vue';
import { RouterLink } from 'vue-router';
import { startTaskSync } from "@/api/tasks.ts";

const confirm = useConfirm();

const deployments = ref<Deployment[] | null>(null);

function deploymentStatusString(deployment: Deployment) {
	if (deployment.completed && deployment.successful) {
		return "Running";
	} else if (deployment.completed && !deployment.successful) {
		return "Failed";
	} else if (!deployment.completed) {
		return "Deploying";
	}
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
			await deleteDeployment(deployment.id);
      startTaskSync();
			deployments.value = await getDeployments();
		}
	});
}

onMounted(async () => {
	deployments.value = await getDeployments();
});

</script>

<template>
	<PageHeader title="Deployments" :search="true" />

	<div class="flex gap-5 flex-col">
		<Skeleton v-if="!deployments" width="10rem" height="4rem" />
		<div v-else-if="deployments.length === 0">You don't have any deployments. <RouterLink to="/templates">Deploy a template</RouterLink>.</div>

		<!-- TODO: should? use CSS grid to align items in the cards -->
		<div v-for="deployment in deployments" :key="deployment.id" class="deployment-card flex justify-between">
			<div class="h-4/5 aspect-square">
				<img v-if="deployment.template_icon" :src="deployment.template_icon" class="min-h-full min-w-full" />
			</div>
			<RouterLink :to="`/templates/${deployment.template_id}`" v-tooltip="'Go to template'" class="flex-1">{{ deployment.template_name || "[Unknown]" }}</RouterLink>

			<div class="list-properties">
				<div>
					<div class="property-key">Status</div>
					<div class="property-value">{{ deploymentStatusString(deployment) }}</div>
				</div>
				<div>
					<div class="property-key">Created</div>
					<div class="property-value" v-tooltip.top="(new Date(deployment.created_at)).toLocaleString()">
						{{ timeAgo((new Date()).getTime() - (new Date(deployment.created_at)).getTime()) }}
					</div>
				</div>
				<div>
					<div class="property-key">ID</div>
					<div class="property-value">{{ deployment.id }}</div>
				</div>
			</div>
			<div class="flex gap-3 mt-1 flex-1 justify-end items-center deployment-controls">
				<Button label="Destroy" severity="danger" @click="destroy($event, deployment)" text v-tooltip.top="'Destroy'">
					<MdIcon :i="mdiTrashCanOutline" width="1.1lh" height="1.1lh" class="py-0" />
				</Button>
				<Button label="Stop" text v-tooltip.top="'Stop'">
					<MdIcon :i="mdiStop" width="1.1lh" height="1.1lh" class="py-0" />
				</Button>
				<Button label="Reboot" text v-tooltip.top="'Reboot'">
					<MdIcon :i="mdiRefresh" width="1.1lh" height="1.1lh" class="py-0" />
				</Button>
				<Button label="Pause" text v-tooltip.top="'Suspend'">
					<MdIcon :i="mdiPause" width="1.1lh" height="1.1lh" class="py-0" />
				</Button>
				<RouterLink :to="`/deployments/${deployment.id}`">
					<Button label="Connect"></Button>
				</RouterLink>
			</div>
		</div>
	</div>
</template>

<style scoped>
.deployment-card {
	padding: 1.25rem;
	border: 1px solid var(--p-menu-border-color);
	border-radius: 12px;
}




.list-properties {
	display: flex;
	justify-content: center;
	align-items: center;
	flex-wrap: wrap;

	&>div {
		margin-left: 1rem;
		margin-right: 1rem;
		text-align: center;
	}
}

.property-key {
	font-size: 12px;
	color: #b5b5b5;
}

.property-value::after {
	/* Extra space added so that element still takes up space, otherwise header jumps down */
	content: "\200b";
	visibility: hidden;
}

.deployment-controls>button {
	padding: 0.3rem;
}
</style>