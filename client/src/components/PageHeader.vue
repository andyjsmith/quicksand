<script lang="ts" setup>
import { mdiArrowLeft, mdiMagnify } from "@mdi/js";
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
  <div class="header-bar mb-6 gap-4">
    <div class="header-bar-left gap-4">
      <RouterLink v-if="props.backLink" :to="props.backLink">
        <Button aria-label="Back" rounded severity="secondary">
          <div class="flex items-center gap-2">
            <MdIcon :i="mdiArrowLeft" size="0.9lh" />
          </div>
        </Button>
      </RouterLink>
      <h1 class="text-3xl">{{ props.title }}</h1>
    </div>
    <div v-if="props.search" class="search-field">
      <MdIcon :i="mdiMagnify" size="1.1lh" />
      <InputText v-model="searchValue" placeholder="Search" type="search" />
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
  align-items: center;
  justify-content: space-between;
  flex-wrap: wrap;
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

.search-field {
  position: relative;
  display: flex;
  align-items: center;
}

.search-field > .mdicon {
  position: absolute;
  left: 0.7rem;
  opacity: 0.5;
  pointer-events: none;
}

.search-field :deep(.p-inputtext) {
  padding-left: 2.2rem;
  width: 16rem;
  max-width: 100%;
}
</style>