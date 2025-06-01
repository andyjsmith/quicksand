<script lang="ts" setup>
import { deleteTemplate, getTemplateAdmin, updateTemplate } from "@/api/templates";
import { onMounted, ref } from "vue";
import TemplateEdit from "@/components/TemplateEdit.vue";
import { TemplateAdmin } from "@/models.ts";
import { useRoute, useRouter } from "vue-router";
import { useMessagesStore } from "@/stores/messages.ts";

const route = useRoute();
const router = useRouter();
const messages = useMessagesStore();

const templateId = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id;

const template = ref<TemplateAdmin | undefined>();

onMounted(async () => {
  template.value = await getTemplateAdmin(templateId);
});

async function save() {
  if (!template.value) return;
  const resp = await updateTemplate(templateId, template.value);
  if (resp === undefined) {
    window.scrollTo(0, 0);
  } else {
    await router.push("/admin/templates");
    messages.showMessage("Template saved", "success");
  }
}

async function remove() {
  const resp = await deleteTemplate(templateId);
  if (resp === undefined) {
    window.scrollTo(0, 0);
  } else {
    await router.push("/admin/templates");
    messages.showMessage("Template deleted", "success");
  }
}

</script>

<template>
  <TemplateEdit v-if="template" :template="template" remove @delete="remove" @save="save" />
</template>

<style>

</style>