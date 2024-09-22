<script setup lang="ts">
import { globalMessage } from '@/store';
import { mdiArrowLeft } from '@mdi/js';
import Button from 'primevue/button';
import InputText from 'primevue/inputtext';
import Message from 'primevue/message';
import { RouterLink } from 'vue-router';
import MdIcon from './MdIcon.vue';

const props = defineProps({
	title: { type: String, required: true },
	search: { type: Boolean, default: false },
	backLink: { type: String, default: undefined }
});

const searchValue = defineModel("searchValue", { type: String, default: "" });

</script>

<template>
	<div class="header-bar mb-6">
		<div class="header-bar-left gap-4">
			<RouterLink v-if="props.backLink" :to="props.backLink">
				<Button severity="secondary" rounded aria-label="Back">
					<div class="flex items-center gap-2">
						<MdIcon :i="mdiArrowLeft" size="0.9lh" />
					</div>
				</Button>
			</RouterLink>
			<h1 class="text-3xl">{{ props.title }}</h1>
			<InputText type="search" placeholder="Search" v-model="searchValue" v-if="props.search" />
		</div>
	</div>

	<Message :closable="true" :severity="globalMessage.severity" class="mb-4" v-if="globalMessage" @close="globalMessage = null">{{ globalMessage.message }}</Message>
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

h1 {
	margin: 0
}
</style>