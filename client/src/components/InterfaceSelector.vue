<script setup lang="ts">
import type { ProxmoxInterface } from '@/models';
import { mdiPowerPlug, mdiPowerPlugOff } from '@mdi/js';
import Select from 'primevue/select';
import type { PropType } from 'vue';
import MdIcon from './MdIcon.vue';

defineProps({
	options: { type: Object as PropType<ProxmoxInterface[] | null> },
});

const model = defineModel({ type: String })

</script>

<template>
	<Select v-model="model" :options="options" option-label="iface" option-value="iface" placeholder="Select an interface" :loading="options === null" empty-message="No interfaces found">
		<template #value="{ value, placeholder }">
			<div class="flex items-center gap-2 flex-1 justify-between" v-if="value">
				<div>
					{{ value }}
					<span v-if="options?.find(i => i.iface === value)?.comments">
						({{ options?.find(i => i.iface === value)?.comments.trim() }})
					</span>
				</div>
				<div>
					<MdIcon :i="mdiPowerPlug" :style="{ color: 'green' }" size="1lh" v-if="options?.find(i => i.iface === value)?.active" />
					<MdIcon :i="mdiPowerPlugOff" :style="{ color: 'red' }" size="1lh" v-else />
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
					<MdIcon :i="mdiPowerPlug" :style="{ color: 'green' }" size="1lh" v-if="option.active" />
					<MdIcon :i="mdiPowerPlugOff" :style="{ color: 'red' }" size="1lh" v-else />
				</div>
			</div>
		</template>
	</Select>
</template>