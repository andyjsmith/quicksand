<script setup lang="ts">
import { getTemplateAdmin, updateTemplate } from "@/api/templates";
import { onMounted, ref } from "vue";
import TemplateEdit from "@/components/TemplateEdit.vue";
import { TemplateAdmin } from "@/models.ts";
import { useRoute, useRouter } from "vue-router";
import { useMessagesStore } from "@/stores/messages.ts";

const route = useRoute();
const router = useRouter();
const messages = useMessagesStore();

const templateId = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id;

const template = ref<TemplateAdmin | null>(null);

onMounted(async () => {
  template.value = await getTemplateAdmin(templateId);
});

async function saveTemplate() {
  const resp = await updateTemplate(templateId, template.value);
  if (resp === null) {
    window.scrollTo(0, 0);
  } else {
    await router.push("/admin/templates");
    messages.showMessage("Template saved", "success");
  }
}

</script>

<template>
  <TemplateEdit v-if="template" :template="template" @save="saveTemplate" />
</template>

<style>

</style>