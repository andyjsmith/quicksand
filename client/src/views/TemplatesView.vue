<script setup lang="ts">
import PageHeader from '@/components/PageHeader.vue';
import TemplateTile from '@/components/TemplateTile.vue';
import { showError } from '@/helpers';
import type { TemplateSanitized } from '@/models';
import { computed, ref } from 'vue';

const templates = ref<TemplateSanitized[]>([]);

const searchValue = ref("");
const filteredTemplates = computed(() => {
	return templates.value.filter(t => t.name.toLowerCase().includes(searchValue.value.toLowerCase()));
});


async function getTemplates() {
	let resp = await fetch('/api/v1/templates');
	if (!resp.ok) {
		showError("Failed to get templates", resp);
		return;
	}

	templates.value = await resp.json();
}

getTemplates();

</script>

<template>
	<PageHeader title="Templates" v-model:search-value="searchValue" :search="true" />

	<div class="flex gap-5 flex-wrap">
		<TemplateTile v-for="template in filteredTemplates" :key="template.id" :template="template" />
	</div>
	<div v-if="filteredTemplates.length === 0 && templates.length > 0">No templates matched your search.</div>
	<div v-if="templates.length === 0">No templates found.</div>
</template>
