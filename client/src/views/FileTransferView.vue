<script lang="ts" setup>
import PageHeader from "@/components/PageHeader.vue";
import { onMounted, ref } from "vue";
import { getDeployments } from "@/api/deployments.ts";
import type { Deployment, FileItem } from "@/models.ts";
import Select, { type SelectChangeEvent } from "primevue/select";
import { agentDownloadFile, agentListFiles } from "@/api/files.ts";
import { mdiDownload, mdiLock } from "@mdi/js";
import Button from "primevue/button";
import MdIcon from "@/components/MdIcon.vue";
import { humanFileSize, timeAgo } from "@/helpers";

const deployments = ref<Deployment[] | undefined>();
const selectedSource = ref<Deployment | undefined>();

const filesLoading = ref<boolean>(false);
const files = ref<FileItem[] | undefined>();

async function selectedDeploymentChanged(event: SelectChangeEvent) {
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
              @change="selectedDeploymentChanged">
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