<script lang="ts" setup>
import MdIcon from "@/components/MdIcon.vue";
import TooltipChip from "@/components/TooltipChip.vue";
import { TemplateAdmin } from "@/models";
import { mdiClose, mdiPlus } from "@mdi/js";
import Button from "primevue/button";
import Card from "primevue/card";
import InputText from "primevue/inputtext";
import Textarea from "primevue/textarea";
import ToggleSwitch from "primevue/toggleswitch";
import { nextTick, type PropType } from "vue";
import type { FileUploadSelectEvent } from "primevue";
import { useConfirm } from "primevue/useconfirm";


const props = defineProps({
  template: { type: Object as PropType<TemplateAdmin>, required: true },
  remove: { type: Boolean, default: false }
});

const emit = defineEmits<{
  (e: "save"): void
  (e: "delete"): void
}>();

const confirm = useConfirm();

const addSoftware = () => {
  props.template?.software.push("");
  nextTick(() => {
    const newElement = document.querySelector("#software-list > .software-item:last-of-type .p-inputtext");
    if (newElement) {
      (newElement as HTMLInputElement).focus();
    }
  });
};

function onIconUpload(e: FileUploadSelectEvent) {
  if (e.files.length === 0) return;
  const file = e.files[0];
  const reader = new FileReader();
  reader.onload = async (e) => {
    if (e.target && typeof e.target.result === "string" && props.template) {
      props.template.icon = e.target.result;
    }
  };

  reader.readAsDataURL(file);
}

function onDelete(event: MouseEvent) {
  confirm.require({
    target: event.currentTarget as HTMLElement,
    header: "Delete Template",
    message: "Are you sure you want to PERMANENTLY delete this template?",
    group: "dialog",
    rejectProps: {
      label: "Cancel",
      severity: "secondary",
      outlined: true
    },
    acceptProps: {
      label: "Delete",
      severity: "danger"
    },
    accept: () => {
      emit("delete");
    }
  });
}

</script>

<template>
  <div v-if="template" class="form">
    <Card>
      <template #title>Template Info</template>
      <template #content>
        <div v-if="template.id" class="mb-4 opacity-70">ID: {{ template.id }}</div>
        <div class="field">
          <label for="name">Status</label>
          <div class="flex items-center gap-2">
            <ToggleSwitch v-model="template.enabled" />
            <span v-if="template.enabled">Enabled</span>
            <span v-else>Disabled</span>
          </div>
        </div>
        <div class="field">
          <label for="name">Name</label>
          <InputText id="name" v-model="template.name" type="text" />
        </div>
        <div class="field">
          <label for="name">Subtitle</label>
          <InputText id="subtitle" v-model="template.subtitle" type="text" />
        </div>
        <div class="field">
          <label for="description">Description</label>
          <Textarea id="description" v-model="template.description" rows="5" />
        </div>
        <div class="field items-start">
          <label for="icon">Icon</label>
          <img v-if="template.icon" :src="template.icon" alt="Tempalte icon" height="68" width="68" />
          <Button
            v-if="template.icon" aria-label="Clear icon" severity="secondary" size="small"
            @click="template.icon = ''">
            <MdIcon :i="mdiClose" size="1lh" />
          </Button>
          <FileUpload
            v-if="!template.icon" :auto="true" :max-file-size="1048576" accept="image/*" choose-label="Browse"
            custom-upload
            mode="basic" @select="onIconUpload" />
        </div>
        <div class="field">
          <label for="software">Software
            <TooltipChip text="List software present on the VM. It is recommended to add version numbers as well." />
          </label>
          <div id="software-list">
            <div v-for="(_, i) in template.software" :key="i" class="software-item">
              <div class="flex items-center gap-2">
                <InputText v-model="template.software[i]" type="text" @keydown.enter="addSoftware" />
                <Button aria-label="Delete" severity="secondary" size="small" @click="template.software.splice(i, 1)">
                  <MdIcon :i="mdiClose" size="1lh" />
                </Button>
              </div>
            </div>
            <Button aria-label="Add" size="small" @click="template.software.push('')">
              <MdIcon :i="mdiPlus" size="1lh" />
            </Button>
          </div>
        </div>
      </template>
    </Card>

    <Card>
      <template #title>VM Configuration</template>
      <template #content>
        <h2 class="text-2xl"></h2>
        <div class="field">
          <label for="vmid">
            VMID
            <TooltipChip text="The VMID of the template in Proxmox, e.g. 101" />
          </label>
          <InputNumber v-model="template.vmid" :use-grouping="false" input-id="vmid" />
        </div>
        <div class="field">
          <label for="username">Username
            <TooltipChip text="Username for the user on the VM" />
          </label>
          <InputText id="username" v-model="template.username" type="text" />
        </div>
        <div class="field">
          <label for="password">Password
            <TooltipChip
              text="Password for the user on the VM. Note that this will be stored in plaintext and may be accessible by the user." />
          </label>
          <InputText id="password" v-model="template.password" type="password" />
        </div>
        <div class="field">
          <label for="iface">Interface Name
            <TooltipChip
              text="Name of the network interface on the VM used to connect, e.g. 'eth0' on Linux or 'Ethernet' on Windows" />
          </label>
          <InputText id="iface" v-model="template.iface" type="text" />
        </div>
      </template>
    </Card>

    <Button label="Save" severity="success" type="submit" value="Save" @click="emit('save')" />
    <Button
      v-if="props.remove" class="ml-4" label="Delete" severity="danger" type="submit" value="Delete"
      @click="onDelete" />
  </div>
</template>

<style>
.form .field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  margin-bottom: 1rem;
}

.form .field:last-child {
  margin-bottom: 0;
}

.form .field > label {
  display: flex;
  gap: 0.25rem;
}

#software-list {
  display: flex;
  flex-direction: column;
  gap: 0.5rem;
  align-items: flex-start;
}
</style>