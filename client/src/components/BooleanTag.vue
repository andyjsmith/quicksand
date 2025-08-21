<script setup lang="ts">
import MdIcon from "@/components/MdIcon.vue";
import { mdiCheck, mdiClose } from "@mdi/js";

defineProps({
  value: {
    type: Boolean,
    required: true,
  },
  trueLabel: {type: String, default: "Yes"},
  falseLabel: {type: String, default: "No"}
});
</script>

<template>
  <Tag v-if="value" severity="success">
    <MdIcon :i="mdiCheck" /> {{trueLabel}}
  </Tag>
  <Tag v-else severity="danger">
    <MdIcon :i="mdiClose" /> {{falseLabel}}
  </Tag>
</template>

<style scoped>

</style>