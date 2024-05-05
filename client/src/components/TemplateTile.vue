<script setup lang="ts">
import { complementaryTextColor } from '@/helpers';
import type { Template } from '@/models';
import { computed } from 'vue';

const props = defineProps<{
	template: Template
}>();

const textColor = computed(() => complementaryTextColor(props.template.color));

</script>

<template>
	<RouterLink :to="`/templates/${props.template.id}`" class="rounded-lg max-w-80 min-w-80 h-28 flex flex-1 items-center gap-3 py-2 px-3 text-left" :style="{ backgroundColor: '#' + props.template.color }">
		<div class="h-4/5 aspect-square">
			<img :src="props.template.icon" class="min-h-full min-w-full" />
		</div>
		<div class="text-xl" :style="{ color: textColor }">{{ props.template.name }}</div>
	</RouterLink>
</template>

<style scoped>
a:hover {
	text-decoration: none;
}
</style>