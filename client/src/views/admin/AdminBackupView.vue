<script lang="ts" setup>

import { backupUrl, restoreBackup } from "@/api/backup.ts";
import { ref } from "vue";
import type { FileUploadSelectEvent } from "primevue";
import { useConfirm } from "primevue/useconfirm";
import { useMessagesStore } from "@/stores/messages.ts";

const confirm = useConfirm();
const messages = useMessagesStore();

const src = ref<string | null>(null);

const confirmRestore = () => {
  confirm.require({
    message: "Are you sure you want to restore this backup? ALL EXISTING CONFIGURATION AND DATA WILL BE WIPED!",
    header: "Restore Backup",
    group: "dialog",
    rejectProps: {
      label: "Cancel",
      severity: "secondary",
      outlined: true
    },
    acceptProps: {
      label: "Restore Backup",
      severity: "danger"
    },
    accept: async () => {
      if (!src.value) return;
      const result = await restoreBackup(src.value);
      if (result) {
        messages.showMessage("Backup has been restored successfully. You should probably restart all services.", "success");
      }
    },
    reject: () => {
      src.value = null;
    }
  });
};


function onRestoreFileSelect(event: FileUploadSelectEvent) {
  const file = event.files[0];
  const reader = new FileReader();

  reader.onload = async (e) => {
    src.value = e.target?.result as string | null;
    confirmRestore();
  };

  reader.readAsText(file);
}

</script>

<template>
  <Card>
    <template #title>Backup</template>
    <template #content>
      <p>Download a backup of all your templates, users, and configuration.</p>
      <Message severity="warn">Warning: Backups contain sensitive information, such as user credentials and VM
        passwords.
      </Message>
      <form id="form" :action="backupUrl" method="POST">
        <Button class="mt-4" type="submit">Download Backup</Button>
      </form>
    </template>
  </Card>

  <Card style="background-color: #ff000020; border-color: #ff000020;">
    <template #title>Restore</template>
    <template #content>
      Restore a backup of your database and configuration. All existing configuration will be deleted.
      <FileUpload
        accept=".conf" auto choose-label="Restore Backup" class="p-button-danger mt-4" custom-upload
        mode="basic" @select="onRestoreFileSelect" />
    </template>
  </Card>
</template>

<style scoped>
.p-fileupload {
  display: block;
}
</style>