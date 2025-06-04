<script lang="ts" setup>
import { getEvents } from "@/api/events";
import type { EventInfo } from "@/models";
import Card from "primevue/card";
import Column from "primevue/column";
import DataTable, { type DataTablePageEvent } from "primevue/datatable";
import { onMounted, ref } from "vue";

const virtualEvents = ref<EventInfo[]>([]);
const totalEvents = ref(0);
const limit = ref(10);
const loading = ref(false);

onMounted(() => {
  loadLazy();
});

async function loadLazy(event?: DataTablePageEvent) {
  loading.value = true;
  const page = event?.page ?? 0;
  const first = event?.first ?? 0;
  const loadedEvents = await getEvents({ limit: limit.value, offset: page * limit.value });
  if (!loadedEvents) return;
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