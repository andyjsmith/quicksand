<script lang="ts" setup>
import { ref } from "vue";
import { TemplateAdmin } from "@/models.ts";
import TemplateEdit from "@/components/TemplateEdit.vue";
import { useRouter } from "vue-router";
import { useMessagesStore } from "@/stores/messages.ts";
import { api } from "@/api/api.ts";

const router = useRouter();
const messages = useMessagesStore();

const template = ref<TemplateAdmin>(new TemplateAdmin());

async function saveTemplate() {
  const resp = await api.template.create(template.value);
  if (resp === undefined) {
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