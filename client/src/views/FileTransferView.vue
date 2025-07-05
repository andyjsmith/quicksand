<script lang="ts" setup>
import PageHeader from "@/components/PageHeader.vue";
import { onMounted, reactive, ref } from "vue";
import { type Deployment, type FileItem, FileType } from "@/models.ts";
import Select from "primevue/select";
import { agentDownloadFile, agentListFiles, agentUploadFile } from "@/api/files.ts";
import { mdiDownload, mdiFileDocumentOutline, mdiFolder, mdiLock, mdiRefresh } from "@mdi/js";
import Button from "primevue/button";
import MdIcon from "@/components/MdIcon.vue";
import { humanFileSize, timeAgo } from "@/helpers";
import type { FileUploadSelectEvent } from "primevue";
import { useMessagesStore } from "@/stores/messages.ts";
import Dialog from "primevue/dialog";
import ProgressBar from "primevue/progressbar";
import { useDeploymentsStore } from "@/stores/deployments.ts";
import { useRoute } from "vue-router";

const route = useRoute();

const deployments = useDeploymentsStore();
const selectedSource = ref<Deployment | undefined>();
const uploadStatus = reactive({
  progress: 0,
  progressStr: "",
  isUploading: false,
  fileName: ""
});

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

async function downloadFile(data: FileItem, encrypt: boolean) {
  if (selectedSource.value === undefined) return;
  await agentDownloadFile(selectedSource.value.id, data.name, encrypt);
}

async function uploadFile(e: FileUploadSelectEvent) {
  if (!selectedSource.value) return;
  if (e.files.length === 0) return;
  const file: File = e.files[0];
  useMessagesStore().clear();

  uploadStatus.fileName = file.name;
  uploadStatus.progress = 0;
  uploadStatus.isUploading = true;
  let lastProgress = 0;
  let lastTime = new Date().getTime();
  try {
    await agentUploadFile(selectedSource.value.id, file, (progress) => {
      uploadStatus.progress = progress * 100;
      uploadStatus.progressStr = humanFileSize(Math.floor((progress - lastProgress) * file.size / ((new Date().getTime() - lastTime) / 1000))) + "/s";

      lastProgress = progress;
      lastTime = new Date().getTime();
    });
    await refreshFileList();
    useMessagesStore().showMessage("File uploaded successfully");
  } catch (_) {
    useMessagesStore().showError("Failed to upload file");
  }
  uploadStatus.progress = 0;
  uploadStatus.progressStr = "";
  uploadStatus.isUploading = false;
}

onMounted(async () => {
  await deployments.update();

  // Automatically select source if specified in URL
  if (route.query.deployment) {
    const foundDeployment = deployments.deployments.find((deployment) => deployment.id === route.query.deployment);
    if (foundDeployment) {
      selectedSource.value = foundDeployment;
      await refreshFileList();
    }
  }
});
</script>

<template>
  <PageHeader title="File Transfer" />

  <div class="flex gap-6 items-end mb-8">
    <div class="flex flex-col gap-2">
      <label>Deployment</label>
      <Select
        v-model="selectedSource" :loading="deployments === undefined" :options="deployments.deployments"
        class="w-60"
        empty-message="No deployments found" placeholder="Select a deployment"
        @change="refreshFileList">
        <template #value="{ value, placeholder }">
          <div v-if="value" class="flex gap-2">
            <img v-if="value.template_icon" :src="value.template_icon" alt="Template icon" class="h-lh aspect-square" />
            {{ value.name }}
          </div>
          <span v-else>
				{{ placeholder }}
			</span>
        </template>
        <template #option="{ option }">
          <div class="flex gap-2">
            <img :src="option.template_icon" alt="Template icon" class="h-lh aspect-square" />
            <div>
              {{ option.name }}
            </div>
          </div>
        </template>
      </Select>
    </div>

    <FileUpload
      :auto="true" :disabled="!selectedSource || uploadStatus.isUploading"
      choose-label="Upload File" custom-upload mode="basic" @select="uploadFile" />

    <Button :disabled="filesLoading || !selectedSource" label="Refresh" severity="secondary" @click="refreshFileList">
      <MdIcon :i="mdiRefresh" size="1lh" />
    </Button>
  </div>

  <DataTable
    v-if="selectedSource" :loading="filesLoading" :sort-order="-1" :value="files" removable-sort size="small"
    sort-field="modified" striped-rows>
    <Column :sortable="true" field="type">
      <template #body="{ data }">
        <MdIcon v-if="data.type === FileType.FileTypeDirectory" :i="mdiFolder" />
        <MdIcon v-if="data.type === FileType.FileTypeFile" :i="mdiFileDocumentOutline" />
      </template>
    </Column>
    <Column :sortable="true" field="name" header="Name" />
    <Column :sortable="true" field="size" header="Size">
      <template #body="{ data }">
        {{ humanFileSize(data.size) }}
      </template>
    </Column>
    <Column :sortable="true" field="modified" header="Modified">
      <template #body="{ data }">
        <span v-tooltip.top="new Date(data.modified * 1000).toString()">
          {{ timeAgo(new Date().getTime() - (data.modified * 1000)) }}
        </span>
      </template>
    </Column>
    <Column>
      <template #body="{ data }">
        <Button
          v-tooltip.top="'Download'" aria-haspopup="true" severity="secondary" text
          @click="downloadFile(data, false)">
          <MdIcon :i="mdiDownload" size="1lh" />
        </Button>
        <Button
          v-tooltip.top="'Encrypt and download (password is \'infected\')'" aria-haspopup="true"
          severity="secondary" text
          @click="downloadFile(data, true)">
          <MdIcon :i="mdiLock" size="1lh" />
        </Button>
      </template>
    </Column>
  </DataTable>

  <Dialog
    v-model:visible="uploadStatus.isUploading" :closable="false" :header="'Uploading File'" :style="{ width: '50rem' }"
    modal>
    <div class="flex flex-col gap-4">
      <p>{{ uploadStatus.fileName }}</p>
      <ProgressBar
        v-if="uploadStatus.isUploading" :mode="uploadStatus.progress === 100 ? 'indeterminate' : 'determinate'"
        :show-value="false"
        :value="uploadStatus.progress" class="h-1" />
      <div>{{ uploadStatus.progressStr }}</div>
    </div>
  </Dialog>

</template>

<style scoped>

</style>