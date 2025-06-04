<script lang="ts" setup>
import { mdiInformation } from "@mdi/js";
import MdIcon from "./MdIcon.vue";


const props = defineProps<{
  text: string
}>();

</script>

<template>
  <MdIcon v-tooltip="props.text" :i="mdiInformation" class="inline" size="18" />
</template>
