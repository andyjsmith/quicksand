<script setup lang="ts">
import { ref } from "vue";
import { TemplateAdmin } from "@/models.ts";
import TemplateEdit from "@/components/TemplateEdit.vue";
import { createTemplate } from "@/api/templates.ts";
import { useRoute, useRouter } from "vue-router";
import { useMessagesStore } from "@/stores/messages.ts";

const router = useRouter();
const messages = useMessagesStore();

const template = ref<TemplateAdmin>(new TemplateAdmin());

async function saveTemplate() {
  const resp = await createTemplate(template.value);
  if (resp === null) {
    window.scrollTo(0, 0);
  } else {
    await router.push("/admin/templates");
    messages.showMessage("Template created", "success");
  }
}

</script>

<template>
  <TemplateEdit :template="template" @save="saveTemplate" />
</template>

<style scoped>

</style>