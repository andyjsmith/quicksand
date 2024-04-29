<script setup lang="ts">
import MdIcon from '@/components/MdIcon.vue';
import { mdiAccount, mdiCog } from '@mdi/js';
import InputText from 'primevue/inputtext';

</script>

<template>
	<div class="header-bar">
		<div class="header-bar-left gap-4">
			<h1 class="text-3xl">Templates</h1>
			<InputText type="search" placeholder="Search" />
		</div>
		<div class="header-bar-right gap-4">
			<MdIcon :i="mdiCog" size="40" />
			<MdIcon :i="mdiAccount" size="40" />
		</div>
	</div>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
	Home!<br>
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