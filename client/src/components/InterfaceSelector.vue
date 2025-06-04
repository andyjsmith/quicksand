<script lang="ts" setup>
import type { ProxmoxInterface } from "@/models";
import { mdiPowerPlug, mdiPowerPlugOff } from "@mdi/js";
import Select from "primevue/select";
import type { PropType } from "vue";
import MdIcon from "./MdIcon.vue";

defineProps({
  options: { type: Object as PropType<ProxmoxInterface[] | undefined>, required: true }
});

const model = defineModel({ type: String });

</script>

<template>
  <Select
    v-model="model" :loading="options === null" :options="options" empty-message="No interfaces found"
    option-label="iface"
    option-value="iface" placeholder="Select an interface">
    <template #value="{ value, placeholder }">
      <div v-if="value" class="flex items-center gap-2 flex-1 justify-between">
        <div>
          {{ value }}
          <span v-if="options?.find(i => i.iface === value)?.comments">
						({{ options?.find(i => i.iface === value)?.comments.trim() }})
					</span>
        </div>
        <div>
          <MdIcon
            v-if="options?.find(i => i.iface === value)?.active" :i="mdiPowerPlug" :style="{ color: 'green' }"
            size="1lh" />
          <MdIcon v-else :i="mdiPowerPlugOff" :style="{ color: 'red' }" size="1lh" />
        </div>
      </div>
      <span v-else>
				{{ placeholder }}
			</span>
    </template>
    <template #option="{ option }">
      <div class="flex items-center gap-2 flex-1 justify-between">
        <div>
          {{ option.iface }}
          <span v-if="option.comments">({{ option.comments.trim() }})</span>
        </div>
        <div>
          <MdIcon v-if="option.active" :i="mdiPowerPlug" :style="{ color: 'green' }" size="1lh" />
          <MdIcon v-else :i="mdiPowerPlugOff" :style="{ color: 'red' }" size="1lh" />
        </div>
      </div>
    </template>
  </Select>
</template>