<script setup lang="ts">
import { complementaryTextColor } from '@/helpers';
import type { TemplateSanitized } from '@/models';
import { computed } from 'vue';
import { RouterLink } from 'vue-router';

const props = defineProps<{
	template: TemplateSanitized,
	preview?: boolean
}>();

const textColor = computed(() => complementaryTextColor(props.template.color));

</script>

<template>
	<RouterLink :to="preview ? '' : `/templates/${props.template.id}`" class="template-tile" :style="{ backgroundColor: '#' + props.template.color }" :class="preview && 'preview'">
		<div class="h-4/5 aspect-square" v-if="template.icon">
			<img :src="props.template.icon" class="min-h-full min-w-full" />
		</div>
		<div class="text-xl" :style="{ color: textColor }">{{ props.template.name }}</div>
	</RouterLink>
</template>

<style scoped>
a:hover {
	text-decoration: none;
}

.template-tile {
	border-radius: 0.5rem;
	max-width: 20rem;
	min-width: 20rem;
	height: 7rem;
	display: flex;
	flex: 1 1 0;
	align-items: center;
	gap: 0.75rem;
	padding: 0.5rem 0.75rem;
	text-align: left;
}

.template-tile:hover:not(.preview) {
	opacity: 0.8;
}

.template-tile.preview {
	cursor: default;
}
</style>