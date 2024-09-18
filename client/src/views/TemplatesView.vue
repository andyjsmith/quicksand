<script setup lang="ts">
import { getTemplates } from '@/api/templates';
import PageHeader from '@/components/PageHeader.vue';
import TemplateTile from '@/components/TemplateTile.vue';
import type { Template } from '@/models';
import { computed, onMounted, ref } from 'vue';

const templates = ref<Template[] | null>(null);

const searchValue = ref("");
const filteredTemplates = computed(() => {
	if (!templates.value) {
		return [];
	}
	return templates.value.filter(t => t.name.toLowerCase().includes(searchValue.value.toLowerCase()));
});

onMounted(async () => {
	templates.value = await getTemplates();
})

</script>

<template>
	<PageHeader title="Templates" v-model:search-value="searchValue" :search="true" />
	<div v-if="templates === null">Loading...</div>
	<div v-else>
		<div class="flex gap-5 flex-wrap">
			<TemplateTile v-for="template in filteredTemplates" :key="template.id" :template="template" />
		</div>
		<div v-if="filteredTemplates.length === 0 && templates.length > 0">No templates matched your search.</div>
		<div v-if="templates.length === 0">No templates found.</div>
	</div>
</template>
