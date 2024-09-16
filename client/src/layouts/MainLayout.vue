<script setup lang="ts">
import MdIcon from '@/components/MdIcon.vue';
import { mdiAccount, mdiCog, mdiHome, mdiMonitor, mdiNote, mdiShield, mdiSwapHorizontal, mdiTimerSand } from '@mdi/js';
import Menu from 'primevue/menu';
import type { MenuItem } from 'primevue/menuitem';
import { ref } from 'vue';

const items = ref<MenuItem[]>([
	{
		label: 'Home',
		icon: mdiHome,
		route: "/"
	},
	{
		label: 'Deployments',
		icon: mdiMonitor,
		route: "/deployments"
	},
	{
		label: 'Templates',
		icon: mdiNote,
		route: "/templates"
	},
	{
		label: 'File Transfer',
		icon: mdiSwapHorizontal,
		route: ""
	},
	{
		label: 'Administration',
		icon: mdiShield,
		route: "/admin"
	},
	{
		separator: true,
	},
	{
		label: 'Settings',
		icon: mdiCog,
		route: "/settings"
	},
	{
		label: 'Profile',
		icon: mdiAccount
	}
]);
</script>

<template>
	<div class="flex h-screen">
		<Menu :model="items" class="sidebar">
			<template #start>
				<div class="text-center my-5 flex items-center justify-center">
					<RouterLink to="/">
						<MdIcon :i="mdiTimerSand" size="30" />
					</RouterLink>
				</div>
			</template>
			<template #item="{ item, props }">
				<RouterLink v-if="item.route" :to="item.route" class="p-menu-item-link gap-2">
					<MdIcon :i="item.icon" size="28" />
					<span class="menu-label">{{ item.label }}</span>
				</RouterLink>
				<a v-else :href="item.url" :target="item.target" v-bind="props.action" class="p-menu-item-link gap-2">
					<MdIcon :i="item.icon" size="28" />
					<span class="menu-label">{{ item.label }}</span>
				</a>
			</template>
		</Menu>

		<div class="flex-auto overflow-auto p-6">
			<div class="content">
				<main>
					<slot></slot>
				</main>
			</div>
		</div>
	</div>
</template>

<style>
.sidebar {
	flex: 0 0 auto;
	border-radius: 0;
	border: none;
	border-right: 1px solid var(--p-menu-border-color);
	overflow: auto;
	font-weight: 300;
	font-size: 9pt;
	min-width: 0;
}

.sidebar.p-menu .p-menu-item:not(.p-highlight):not(.p-disabled)>.p-menu-item-content:hover,
.sidebar.p-menu .p-menu-item:not(.p-highlight):not(.p-disabled)>.p-menu-item-content:has(a.router-link-active) {
	color: var(--p-menu-item-focus-color);
	background: var(--p-menu-item-focus-background);
}

.sidebar .p-menu-list {
	gap: 0.4rem;
}

.sidebar .p-menu-item-link {
	padding: 0.45rem;
}

.sidebar .p-menu-item-content {
	border-radius: 0.7rem;

	& .p-menu-item-link {
		flex-direction: column;
	}
}
</style>

<style scoped>
.content {
	max-width: 1200px;
	margin-left: auto;
	margin-right: auto;
}
</style>