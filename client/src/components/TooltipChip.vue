<script setup lang="ts">
import { mdiInformation } from '@mdi/js';
import MdIcon from './MdIcon.vue';


const props = defineProps<{
	text: string
}>();

</script>

<template>
	<MdIcon :i="mdiInformation" v-tooltip="props.text" class="inline" size="18" />
</template>
