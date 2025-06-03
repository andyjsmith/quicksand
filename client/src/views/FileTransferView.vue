<script lang="ts" setup>
import PageHeader from "@/components/PageHeader.vue";
import { onMounted, ref } from "vue";
import { getDeployments } from "@/api/deployments.ts";
import type { Deployment, FileItem } from "@/models.ts";
import Select from "primevue/select";
import { agentDownloadFile, agentListFiles, agentUploadFile } from "@/api/files.ts";
import { mdiDownload, mdiLock } from "@mdi/js";
import Button from "primevue/button";
import MdIcon from "@/components/MdIcon.vue";
import { humanFileSize, timeAgo } from "@/helpers";
import type { FileUploadSelectEvent } from "primevue";
import { useMessagesStore } from "@/stores/messages.ts";
import ProgressBar from "primevue/progressbar";

const deployments = ref<Deployment[] | undefined>();
const selectedSource = ref<Deployment | undefined>();
const uploadProgress = ref<number | undefined>();
const uploadProgressStr = ref<string | undefined>();

const filesLoading = ref<boolean>(false);
const files = ref<FileItem[] | undefined>();

async function refreshFileList() {
  if (!selectedSource.value) return;
  filesLoading.value = true;
  files.value = [];
  const listedFiles = await agentListFiles(selectedSource.value.id);
  filesLoading.value = false;
  if (listedFiles === undefined) return;
  files.value = listedFiles;
}

async function downloadFile(data: FileItem, encrypt: boolean, e: Event) {
  if (selectedSource.value === undefined) return;
  await agentDownloadFile(selectedSource.value.id, data.name, encrypt);
}

async function uploadFile(e: FileUploadSelectEvent) {
  if (!selectedSource.value) return;
  if (e.files.length === 0) return;
  const file: File = e.files[0];
  useMessagesStore().clear();

  uploadProgress.value = 0;
  let lastProgress = 0;
  let lastTime = new Date().getTime();
  try {
    await agentUploadFile(selectedSource.value.id, file, (progress) => {
      uploadProgress.value = progress * 100;
      uploadProgressStr.value = humanFileSize(Math.floor((progress - lastProgress) * file.size / ((new Date().getTime() - lastTime) / 1000))) + "/s";

      lastProgress = progress;
      lastTime = new Date().getTime();
    });
    await refreshFileList();
    useMessagesStore().showMessage("File uploaded successfully");
  } catch (error) {
    useMessagesStore().showError("Failed to upload file");
  }
  uploadProgress.value = undefined;
  uploadProgressStr.value = undefined;
}

onMounted(async () => {
  deployments.value = await getDeployments();
});
</script>

<template>
  <PageHeader title="File Transfer" />

  <div class="flex gap-10">
    <div class="flex flex-col gap-2">
      <label>Deployment</label>
      <Select v-model="selectedSource" :loading="deployments === undefined" :options="deployments"
              class="w-60"
              empty-message="No deployments found" placeholder="Select a deployment"
              @change="refreshFileList">
        <template #value="{ value, placeholder }">
          <div v-if="value" class="flex gap-2">
            <img v-if="value.template_icon" :src="value.template_icon" class="h-lh aspect-square" />
            {{ value.name }}
          </div>
          <span v-else>
				{{ placeholder }}
			</span>
        </template>
        <template #option="{ option }">
          <div class="flex gap-2">
            <img :src="option.template_icon" class="h-lh aspect-square" />
            <div>
              {{ option.name }}
            </div>
          </div>
        </template>
      </Select>
    </div>

    <FileUpload :auto="true" :disabled="!selectedSource || uploadProgress !== undefined"
                chooseLabel="Upload File" customUpload mode="basic" @select="uploadFile" />
    <div>
      <ProgressBar v-if="uploadProgress !== undefined" :mode="uploadProgress === 100 ? 'indeterminate' : 'determinate'"
                   :showValue="false"
                   :value="uploadProgress" class="w-50 h-1" />
      <div>{{ uploadProgressStr }}</div>
    </div>
  </div>

  <DataTable v-if="selectedSource" :loading="filesLoading" :sortOrder="-1" :value="files" removableSort size="small"
             sortField="modified" striped-rows>
    <Column :sortable="true" field="name" header="Name" />
    <Column :sortable="true" field="size" header="Size">
      <template #body="{ data }">
        {{ humanFileSize(data.size) }}
      </template>
    </Column>
    <Column :sortable="true" field="type" header="Type" />
    <Column :sortable="true" field="modified" header="Modified">
      <template #body="{ data }">
        <span v-tooltip.top="new Date(data.modified * 1000).toString()">
          {{ timeAgo(new Date().getTime() - (data.modified * 1000)) }}
        </span>
      </template>
    </Column>
    <Column>
      <template #body="{ data }">
        <Button v-tooltip.top="'Download'" aria-haspopup="true" severity="secondary" text
                @click="downloadFile(data, false, $event)">
          <MdIcon :i="mdiDownload" size="1lh" />
        </Button>
        <Button v-tooltip.top="'Encrypt and download (password is \'infected\')'" aria-haspopup="true"
                severity="secondary" text
                @click="downloadFile(data, true, $event)">
          <MdIcon :i="mdiLock" size="1lh" />
        </Button>
      </template>
    </Column>
  </DataTable>
</template>

<style scoped>

</style>