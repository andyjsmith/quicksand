<script setup lang="ts">
import Menu from 'primevue/menu';
import type { MenuItem } from 'primevue/menuitem';
import { ref } from 'vue';
import { RouterLink } from 'vue-router';

const items = ref<MenuItem[]>([
	{
		label: 'Dashboard',
		route: "/admin"
	},
	{
		label: 'Networks',
		route: "/admin/networks"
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
	<Menu :model="items">
		<template #item="{ item }">
			<RouterLink :to="item.route" class="p-menu-item-link gap-2">
				{{ item.label }}
			</RouterLink>
		</template>
	</Menu>
</template>

<style scoped>
.header-bar {
	display: flex;
	flex-direction: row;
	justify-content: space-between;
}

.header-bar-left,
.header-bar-right {
	display: flex;
	flex-direction: row;
	align-items: center;
}
</style>