<script setup lang="ts">
import { globalMessage } from '@/store';
import InputText from 'primevue/inputtext';
import Message from 'primevue/message';
import MdIcon from './MdIcon.vue';

const props = defineProps({
	title: { type: String, required: true },
	search: { type: Boolean, default: false },
});

const searchValue = defineModel("searchValue", { type: String, default: "" });

</script>

<template>
	<div class="header-bar mb-6">
		<div class="header-bar-left gap-4">
			<h1 class="text-3xl">{{ props.title }}</h1>
			<InputText type="search" placeholder="Search" v-model="searchValue" v-if="props.search" />
		</div>
		<div class="header-bar-right gap-4">
			<MdIcon :i="mdiCog" size="40" />
			<MdIcon :i="mdiAccount" size="40" />
		</div>
	</div>

	<Message closable="true" :severity="globalMessage.severity" class="mb-4" v-if="globalMessage" @close="globalMessage = null">{{ globalMessage.message }}</Message>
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