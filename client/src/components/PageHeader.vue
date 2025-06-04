<script lang="ts" setup>
import { mdiArrowLeft } from "@mdi/js";
import Button from "primevue/button";
import InputText from "primevue/inputtext";
import Message from "primevue/message";
import { RouterLink } from "vue-router";
import MdIcon from "./MdIcon.vue";
import { useMessagesStore } from "@/stores/messages.ts";

const props = defineProps({
  title: { type: String, required: true },
  search: { type: Boolean, default: false },
  backLink: { type: String, default: undefined }
});

const searchValue = defineModel("searchValue", { type: String, default: "" });
const messages = useMessagesStore();

</script>

<template>
  <div class="header-bar mb-6">
    <div class="header-bar-left gap-4">
      <RouterLink v-if="props.backLink" :to="props.backLink">
        <Button aria-label="Back" rounded severity="secondary">
          <div class="flex items-center gap-2">
            <MdIcon :i="mdiArrowLeft" size="0.9lh" />
          </div>
        </Button>
      </RouterLink>
      <h1 class="text-3xl">{{ props.title }}</h1>
      <InputText v-if="props.search" v-model="searchValue" placeholder="Search" type="search" />
    </div>
  </div>

  <Message v-if="messages.text" :closable="true" :severity="messages.severity" class="mb-4" @close="messages.text = ''">
    {{ messages.text }}
  </Message>
</template>

<style scoped>
.header-bar {
  display: flex;
  flex-direction: row;
  justify-content: space-between;
}

.header-bar-left,
.header-bar-right {
  display: flex;
  flex-direction: row;
  align-items: center;
}

h1 {
  margin: 0
}
</style>