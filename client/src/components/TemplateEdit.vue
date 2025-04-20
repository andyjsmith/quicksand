<script setup lang="ts">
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
  template: { type: Object as PropType<TemplateAdmin> },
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
    let newElement = document.querySelector("#software-list > .software-item:last-of-type .p-inputtext");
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
        <div class="mb-4 opacity-70" v-if="template.id">ID: {{ template.id }}</div>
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
          <InputText type="text" v-model="template.name" id="name" />
        </div>
        <div class="field">
          <label for="name">Subtitle</label>
          <InputText type="text" v-model="template.subtitle" id="subtitle" />
        </div>
        <div class="field">
          <label for="description">Description</label>
          <Textarea v-model="template.description" id="description" rows="5" />
        </div>
        <div class="field items-start">
          <label for="icon">Icon</label>
          <img :src="template.icon" width="68" height="68" v-if="template.icon" />
          <Button size="small" severity="secondary" aria-label="Clear icon" @click="template.icon = ''"
                  v-if="template.icon">
            <MdIcon :i="mdiClose" size="1lh" />
          </Button>
          <FileUpload mode="basic" customUpload accept="image/*" :maxFileSize="1048576" @select="onIconUpload"
                      v-if="!template.icon"
                      :auto="true" chooseLabel="Browse" />
        </div>
        <div class="field">
          <label for="software">Software
            <TooltipChip text="List software present on the VM. It is recommended to add version numbers as well." />
          </label>
          <div id="software-list">
            <div v-for="(_, i) in template.software" :key="i" class="software-item">
              <div class="flex items-center gap-2">
                <InputText type="text" v-model="template.software[i]" @keypress.enter="addSoftware" />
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
          <InputNumber v-model="template.vmid" inputId="vmid" :useGrouping="false" />
        </div>
        <div class="field">
          <label for="username">Username
            <TooltipChip text="Username for the user on the VM" />
          </label>
          <InputText type="text" v-model="template.username" id="username" />
        </div>
        <div class="field">
          <label for="password">Password
            <TooltipChip
              text="Password for the user on the VM. Note that this will be stored in plaintext and may be accessible by the user." />
          </label>
          <InputText type="password" v-model="template.password" id="password" />
        </div>
        <div class="field">
          <label for="iface">Interface Name
            <TooltipChip
              text="Name of the network interface on the VM used to connect, e.g. 'eth0' on Linux or 'Ethernet' on Windows" />
          </label>
          <InputText type="text" v-model="template.iface" id="iface" />
        </div>
      </template>
    </Card>

    <Button type="submit" value="Save" @click="emit('save')" label="Save" severity="success" />
    <Button type="submit" value="Delete" @click="onDelete" label="Delete" severity="danger" v-if="props.remove"
            class="ml-4" />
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