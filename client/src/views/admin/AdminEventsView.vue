<script lang="ts" setup>
import type { EventInfo } from "@/models";
import Card from "primevue/card";
import Column from "primevue/column";
import DataTable, { type DataTablePageEvent } from "primevue/datatable";
import { onMounted, ref } from "vue";
import { api } from "@/api/api.ts";
import type { EventsResponse } from "@/api/event.ts";
import { useToast } from "primevue";

const virtualEvents = ref<EventInfo[]>([]);
const totalEvents = ref(0);
const limit = ref(10);
const loading = ref(false);

onMounted(() => {
  loadLazy();
});

const toast = useToast();

async function loadLazy(event?: DataTablePageEvent) {
  loading.value = true;
  const page = event?.page ?? 0;
  const first = event?.first ?? 0;
  let loadedEvents: EventsResponse;
  try {
    loadedEvents = await api.event.list({ limit: limit.value, offset: page * limit.value });
  } catch (e) {
    toast.add({ severity: "error", summary: "Error", detail: (e as Error).message, life: 3000 })
    return;
  }

  totalEvents.value = loadedEvents.total;

  const _virtualEvents = Array.from<EventInfo>({ length: loadedEvents.total });
  _virtualEvents.splice(first, loadedEvents.events.length, ...loadedEvents.events);

  virtualEvents.value = _virtualEvents;
  loading.value = false;
}

</script>

<template>
  <Card>
    <template #title>Event History</template>
    <template #content>
      <p>View high level events performed by users. For full logging, see
        <RouterLink to="/admin/logs">Logs</RouterLink>
        .
      </p>

      <DataTable
        :loading="loading" :paginator="true" :rows="limit" :rows-per-page-options="[10, 50, 100, 500]"
        :value="virtualEvents" @page="loadLazy" @update:rows="limit = $event">
        <Column field="id" header="ID"></Column>
        <Column field="type_string" header="Type"></Column>
        <Column field="timestamp" header="Time"></Column>
        <Column field="username" header="User"></Column>
        <Column field="message" header="Message"></Column>
      </DataTable>
    </template>
  </Card>
</template>

<style></style>