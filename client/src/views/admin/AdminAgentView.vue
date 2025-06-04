<script lang="ts" setup>
import { getTemplatesAdmin } from "@/api/templates";
import MdIcon from "@/components/MdIcon.vue";
import TooltipChip from "@/components/TooltipChip.vue";
import type { TemplateAdmin } from "@/models";
import { mdiDownload } from "@mdi/js";
import Button from "primevue/button";
import Card from "primevue/card";
import InputText from "primevue/inputtext";
import RadioButton from "primevue/radiobutton";
import Select from "primevue/select";
import Tag from "primevue/tag";
import ToggleSwitch from "primevue/toggleswitch";
import { computed, onMounted, ref } from "vue";

type Architecture = {
  value: string,
  supported: boolean
}

type Platform = {
  name: string,
  value: string,
  supported: boolean,
  architectures: Architecture[]
}

const platformOptions: Platform[] = [
  {
    name: "Linux",
    value: "linux",
    supported: true,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm64", supported: true },
      { value: "arm", supported: false },
      { value: "loong64", supported: false },
      { value: "mips", supported: false },
      { value: "mips64", supported: false },
      { value: "mips64le", supported: false },
      { value: "mipsle", supported: false },
      { value: "ppc64", supported: false },
      { value: "ppc64le", supported: false },
      { value: "riscv64", supported: false },
      { value: "s390x", supported: false }
    ]
  },
  {
    name: "Windows",
    value: "windows",
    supported: true,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm64", supported: true },
      { value: "arm", supported: false }
    ]
  },
  {
    name: "macOS",
    value: "darwin",
    supported: true,
    architectures: [
      { value: "amd64", supported: true },
      { value: "arm64", supported: true }
    ]
  },
  {
    name: "AIX",
    value: "aix",
    supported: false,
    architectures: [
      { value: "ppc64", supported: false }
    ]
  },
  {
    name: "Android",
    value: "android",
    supported: false,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm64", supported: true },
      { value: "arm", supported: false }
    ]
  },
  {
    name: "DragonFly",
    value: "dragonfly",
    supported: false,
    architectures: [
      { value: "amd64", supported: true }
    ]
  },
  {
    name: "FreeBSD",
    value: "freebsd",
    supported: false,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm64", supported: true },
      { value: "arm", supported: false },
      { value: "riscv64", supported: false }
    ]
  },
  {
    name: "illumos",
    value: "illumos",
    supported: false,
    architectures: [
      { value: "amd64", supported: true }
    ]
  },
  {
    name: "iOS",
    value: "ios",
    supported: false,
    architectures: [
      { value: "amd64", supported: true },
      { value: "arm64", supported: true }
    ]
  },
  {
    name: "NetBSD",
    value: "netbsd",
    supported: false,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm64", supported: true },
      { value: "arm", supported: false }
    ]
  },
  {
    name: "OpenBSD",
    value: "openbsd",
    supported: false,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm64", supported: true },
      { value: "arm", supported: false },
      { value: "ppc64", supported: false },
      { value: "riscv64", supported: false }
    ]
  },
  {
    name: "Plan 9",
    value: "plan9",
    supported: false,
    architectures: [
      { value: "amd64", supported: true },
      { value: "386", supported: true },
      { value: "arm", supported: false }
    ]
  },
  {
    name: "Solaris",
    value: "solaris",
    supported: false,
    architectures: [
      { value: "amd64", supported: true }
    ]
  }
];

const templates = ref<TemplateAdmin[] | undefined>();

onMounted(async () => {
  templates.value = await getTemplatesAdmin();
});


const selectedTemplate = ref<TemplateAdmin | undefined>();
const selectedPlatform = ref<string | undefined>();
const selectedArchitecture = ref<Architecture | undefined>();
const showUnofficialOptions = ref(false);
const sharedFilesPath = ref("");

const isAgentFormValid = computed(() => {
  if (
    !selectedPlatform.value ||
    !selectedTemplate.value ||
    !selectedArchitecture.value ||
    !sharedFilesPath.value
  ) {
    return false;
  }

  const platform = platformOptions.find(p => p.value === selectedPlatform.value);
  if (!platform) {
    return false;
  }

  const architecture = platform.architectures.find(a => a.value === selectedArchitecture.value?.value);
  if (!architecture) {
    return false;
  }

  return true;
});

</script>

<template>
  <Card>
    <template #title>Download Quicksand Agent</template>
    <template #content>
      <div class="input-columns">
        <div class="input-group">
          <label for="inputId">Template</label>
          <Select
            v-model="selectedTemplate" :options="templates" filter input-id="template"
            option-label="name" placeholder="Select a template" />
        </div>

        <div v-if="selectedTemplate" class="input-group">
          <label for="interface">Network Interface
            <TooltipChip
              text="The network interface Quicksand Agent will bind to on the template VM. If you change the template's management interface, you must generate the agent again." />
          </label>
          <Tag :value="selectedTemplate?.iface" input-id="interface" severity="secondary" />
        </div>
      </div>

      <div class="input-columns">
        <div class="input-group">
          <label>Platform</label>
          <div
            v-for="platform in platformOptions.filter(p => p.supported || showUnofficialOptions)"
            :key="platform.value" class="flex items-center">
            <RadioButton v-model="selectedPlatform" :input-id="platform.value" :value="platform.value" name="dynamic" />
            <label :for="platform.value" class="ml-2">{{ platform.name }}</label>
          </div>
        </div>

        <div v-if="selectedPlatform" class="input-group">
          <label>Architecture</label>
          <div
            v-for="arch in platformOptions.find(p => p.value === selectedPlatform)?.architectures.filter(a => a.supported || showUnofficialOptions)"
            :key="arch.value" class="flex items-center">
            <RadioButton v-model="selectedArchitecture" :input-id="arch.value" :value="arch" name="dynamic" />
            <label :for="arch.value" class="ml-2">{{ arch.value }}</label>
          </div>
        </div>
      </div>

      <div class="input-inline">
        <ToggleSwitch v-model="showUnofficialOptions" input-id="show-unofficial-opts" />
        <label for="show-unofficial-opts">Show unofficial platforms</label>
      </div>

      <div class="input-group">
        <label for="shared-files-path">Shared files directory
          <TooltipChip
            text="Absolute path to the directory where files are uploaded to and downloaded from. E.g. /mnt/shared or C:\shared"></TooltipChip>
        </label>
        <InputText id="shared-files-path" v-model="sharedFilesPath" class="w-full max-w-lg" />
      </div>

      <Button :disabled="!isAgentFormValid" class="mt-6">
        <MdIcon :i="mdiDownload" size="1lh" />
        Generate Agent
      </Button>
    </template>
  </Card>
</template>