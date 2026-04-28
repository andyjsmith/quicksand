<!-- Heavily adapted from https://github.com/Pictogrammers/vue-icon/blob/master/lib/svg-icon.vue -->
<script lang="ts" setup>
import { computed, type PropType } from "vue";

const props = defineProps({
  i: { type: String, required: true },
  size: { type: [String, Number], default: "1lh" },
  width: { type: [String, Number], default: undefined },
  height: { type: [String, Number], default: undefined },
  viewbox: { type: String, default: "0 0 24 24" },
  flip: {
    type: String as PropType<"horizontal" | "vertical" | "both" | "none">,
    validator: (value: string) => ["horizontal", "vertical", "both", "none"].includes(value),
    default: "none"
  },
  rotate: { type: Number, default: 0 }
});

const rotation = computed(() => props.rotate + "deg");
const flipX = computed(() => ["both", "horizontal"].includes(props.flip) ? "-1" : "1");
const flipY = computed(() => ["both", "vertical"].includes(props.flip) ? "-1" : "1");
</script>

<template>
  <svg v-if="i" :height="height || props.size" :viewBox="props.viewbox" :width="width || props.size" class="mdicon">
    <path :d="i" />
  </svg>
</template>

<style scoped>
svg {
  transform: rotate(v-bind(rotation)) scale(v-bind(flipX), v-bind(flipY));
}

path {
  fill: currentColor;
}
</style>