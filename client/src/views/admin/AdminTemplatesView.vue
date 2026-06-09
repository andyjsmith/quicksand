<script lang="ts" setup>
import MdIcon from "@/components/MdIcon.vue";
import { timeAgo } from "@/helpers";
import { mdiCheck, mdiClose, mdiPlus } from "@mdi/js";
import Button from "primevue/button";
import Card from "primevue/card";
import Column from "primevue/column";
import DataTable from "primevue/datatable";
import { onMounted } from "vue";
import { useTemplatesStore } from "@/stores/templates.ts";

const templates = useTemplatesStore();

onMounted(() => {
  templates.update();
});

const formattedTime = (time: string) => timeAgo(new Date().getTime() - new Date(time + "Z").getTime());

</script>

<template>
  <Card>
    <template #title>
      <div class="flex items-center justify-between gap-4">
        <span>Templates</span>
        <Button class="gap-1.5" @click="$router.push('/admin/templates/new')">
          <MdIcon :i="mdiPlus" size="1lh" />
          Create Template
        </Button>
      </div>
    </template>
    <template #content>
      <p class="mb-4">All templates are available below. Click a template to edit it or remove it.</p>
      <DataTable
        :value="templates.templates" removable-sort selection-mode="single"
        @row-select="e => $router.push(`/admin/templates/${e.data.id}`)">
        <Column :sortable="true" field="name" header="Name"></Column>
        <Column :sortable="true" field="enabled" header="Enabled">
          <template #body="{ data }">
            <MdIcon :i="data.enabled ? mdiCheck : mdiClose" size="1lh" />
          </template>
        </Column>
        <Column field="icon" header="Icon">
          <template #body="{ data }">
            <img :src="data.icon" alt="Template icon" style="width: auto; height: 1lh;" />
          </template>
        </Column>
        <Column :sortable="true" field="created_at" header="Created">
          <template #body="{ data }">
						<span :title="data.created_at">
							{{ formattedTime(data.created_at) }}
						</span>
          </template>
        </Column>
        <Column :sortable="true" field="created_by" header="Author"></Column>
        <Column :sortable="true" field="id" header="ID"></Column>
      </DataTable>
    </template>
  </Card>

  <Card>
    <template #title>Icons</template>
    <template #content>
      <p>TODO: Ability to add/remove custom icons</p>
    </template>
  </Card>
</template>

<style></style>
