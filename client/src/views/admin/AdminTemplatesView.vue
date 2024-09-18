<script setup lang="ts">
import { getTemplates } from '@/api/templates';
import MdIcon from '@/components/MdIcon.vue';
import { timeAgo } from '@/helpers';
import type { Template } from '@/models';
import { mdiCheck, mdiClose, mdiPlus } from '@mdi/js';
import Button from 'primevue/button';
import Card from 'primevue/card';
import Column from 'primevue/column';
import DataTable from 'primevue/datatable';
import { onMounted, ref } from 'vue';

const templates = ref<Template[] | null>(null);

onMounted(async () => {
	templates.value = await getTemplates();
})

const formattedTime = (time: string) => timeAgo(new Date().getTime() - new Date(time).getTime());

</script>

<template>
	<Card>
		<template #title>Templates <Button label="Create Template" @click="$router.push('/admin/templates/create')">
				<MdIcon :i="mdiPlus" size="1lh" /> Create Template
			</Button></template>
		<template #content>
			<p>All templates are available below. Click a template to edit it or remove it.</p>
			<DataTable :value="templates" removableSort selectionMode="single" @row-select="e => $router.push(`/admin/templates/${e.data.id}`)">
				<Column field="name" header="Name" sortable></Column>
				<Column field="enabled" header="Enabled" sortable>
					<template #body="{ data }">
						<MdIcon :i="data.enabled ? mdiCheck : mdiClose" size="1lh" />
					</template>
				</Column>
				<Column field="icon" header="Icon">
					<template #body="{ data }">
						<img :src="data.icon" style="width: auto; height: 1lh;" />
					</template>
				</Column>
				<Column field="color" header="Color">
					<template #body="{ data }">
						<div class="w-4 h-4 rounded-full" :style="`background-color: #${data.color}`"></div>
					</template>
				</Column>
				<Column field="created_at" header="Created" sortable>
					<template #body="{ data }">
						<span :title="data.created_at">
							{{ formattedTime(data.created_at) }}
						</span>
					</template>
				</Column>
				<Column field="created_by" header="Author" sortable></Column>
				<Column field="id" header="ID" sortable></Column>
			</DataTable>
		</template>
	</Card>

	<Card>
		<template #title>Icons</template>
		<template #content>
			<p>TODO: Ability to add/remove custom icons</p>
		</template>
	</Card>
</template>

<style>
.p-card {
	margin-bottom: 2rem;
}
</style>
