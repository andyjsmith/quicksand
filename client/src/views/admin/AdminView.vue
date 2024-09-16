<script setup lang="ts">
import PageHeader from '@/components/PageHeader.vue';
import Menu from 'primevue/menu';
import type { MenuItem } from 'primevue/menuitem';
import { ref } from 'vue';

const items = ref<MenuItem[]>([
	{
		label: 'Home',
		route: "/admin"
	},
	{
		label: 'Quotas',
		route: "/admin/quotas"
	},
	{
		label: 'Icons',
		route: "/admin/icons"
	}
]);
</script>

<template>
	<PageHeader title="Administration" />

	<Menu :model="items">
		<template #item="{ item }">
			<RouterLink :to="item.route" class="p-menu-item-link gap-2">
				<span class="menu-label">{{ item.label }}</span>
			</RouterLink>
		</template>
	</Menu>
</template>

<style></style>