<script setup lang="ts">
import { deleteDeployment, getDeployment } from "@/api/deployments";
import MdIcon from "@/components/MdIcon.vue";
import Clipboard from "@/guac/clipboard";
import states from "@/guac/states";
import type { Deployment } from "@/models";
import {
  mdiArrowLeft,
  mdiCamera,
  mdiChevronLeft,
  mdiChevronRight,
  mdiClipboardOutline,
  mdiDrag,
  mdiFullscreen,
  mdiTrashCan,
  mdiVolumeHigh,
  mdiVolumeOff
} from "@mdi/js";
import Guacamole from "guacamole-common-js";
import Accordion from "primevue/accordion";
import AccordionTab from "primevue/accordiontab";
import Button from "primevue/button";
import Dropdown from "primevue/dropdown";
import ProgressBar from "primevue/progressbar";
import Textarea from "primevue/textarea";
import { useConfirm } from "primevue/useconfirm";
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";
import { API_HOST, API_PATH } from "@/api/api.ts";
import { useMessagesStore } from "@/stores/messages.ts";

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const messages = useMessagesStore();

const deploymentId = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id;
const deployment = ref<Deployment | null>(null);

const wsUrl = `ws://${API_HOST}/${API_PATH}/guac/tunnel`;

const clipboardText = ref("");
const display = ref<Guacamole.Display | null>(null);
const client = ref<Guacamole.Client | null>(null);
const keyboard = ref<Guacamole.Keyboard | null>(null);
const mouse = ref<Guacamole.Mouse | null>(null);
const connectionState = ref(states.IDLE);
const errorMessage = ref<string | undefined>("");
const args = ref<{ [k: string]: string }>({});
const displayEl = ref<HTMLDivElement | null>(null);
const viewportEl = ref<HTMLDivElement | null>(null);
// &enable-menu-animations=true

const expanderEl = ref<HTMLDivElement | null>(null);
const draggerEl = ref<HTMLDivElement | null>(null);
const expanderOffset = ref(200);
const expanderMoving = ref(false);
const sidebarExpanded = ref(false);
const currentlyTyping = ref(false);

const volumeMuted = ref(false);

type Keys = (number | string)[] | string;

type KeyCombo = {
  name: string;
  value: Keys;
}

// https://guacamole.apache.org/doc/guacamole-common-js/main_webapp_modules_Keyboard.js.html
const CONTROL = 0xFFE3;
const ALT = 0xFFE9;
const DELETE = 0xFFFF;
const ESCAPE = 0xFF1B;
const SHIFT = 0xFFE1;
const WIN = 0xFFE7;

const keyCombos: KeyCombo[] = [
  { name: "Ctrl+Alt+Delete", value: [CONTROL, ALT, DELETE] },
  { name: "Ctrl+Shift+Esc", value: [CONTROL, SHIFT, ESCAPE] },
  { name: "Win+Period", value: [WIN, "."] }
];

const selectedKeyCombo = ref<KeyCombo>(keyCombos[0]);

let clipboard: Clipboard;

const connectionDescription = computed<string>(() => {
  switch (connectionState.value) {
    case states.CONNECTING:
    case states.WAITING:
      return "Connecting";
    case states.CLIENT_ERROR:
      return "An error occurred when trying to connect.";
    case states.TUNNEL_ERROR:
      return "Tunnel error";
    case states.DISCONNECTED:
      return "Disconnected";
    case states.IDLE:
      return "Idle";
  }
  return "";
});

let thumbnailInterval: number;

onUnmounted(() => {
  if (client.value) {
    client.value.disconnect();
  }

  clearInterval(thumbnailInterval);
});

onMounted(async () => {
  // Get deployment
  deployment.value = await getDeployment(deploymentId);
  if (deployment.value === null) {
    errorMessage.value = messages.text;
    return;
  }

  connect();

  thumbnailInterval = setInterval(async () => {
    updateThumbnail(deploymentId);
  }, 15 * 1000);
});

function downloadDataUrl(url: string, filename: string) {
  const link = document.createElement("a");
  link.setAttribute("download", filename);
  link.href = url;
  document.body.appendChild(link);
  link.click();
  link.remove();
}

function downloadScreenshot() {
  if (!displayEl.value) return;
  const canvas = displayEl.value.getElementsByTagName("canvas")[0];
  downloadDataUrl(canvas.toDataURL(), `screenshot-${(new Date()).toISOString()}.png`);
}

async function typeClipboardText() {
  await sendKeySequence(clipboardText.value);
}

function pasteClipboard() {
  if (!client.value) return;

  clipboard.cache = {
    type: "text/plain",
    data: clipboardText.value
  };
  clipboard.setRemoteClipboard();
}

function copyClipboard() {
  if (clipboard.cache && typeof clipboard.cache.data === "string") {
    clipboardText.value = clipboard.cache.data;
  }
}

function resize() {
  if (!client.value || !display.value) return;

  const elm = viewportEl.value;
  if (!elm || !elm.offsetWidth) {
    // resize is being called on the hidden window
    return;
  }

  let pixelDensity = window.devicePixelRatio || 1;
  const width = elm.clientWidth * pixelDensity;
  const height = elm.clientHeight * pixelDensity;
  if (display.value.getWidth() !== width || display.value.getHeight() !== height) {
    client.value.sendSize(width, height);
    console.log("Display", display.value.getWidth(), display.value.getHeight());
    console.log("Resized", width, height);
  }

  setTimeout(() => {
    if (!display.value) return;
    const scale = Math.min(
      elm.clientWidth / Math.max(display.value.getWidth(), 1),
      elm.clientHeight / Math.max(display.value.getHeight(), 1)
    );
    display.value.scale(scale);
  }, 500);
}

function installKeyboard() {
  if (!keyboard.value) return;

  keyboard.value.onkeydown = keysym => {
    if (!client.value) return;
    client.value.sendKeyEvent(1, keysym);
  };
  keyboard.value.onkeyup = keysym => {
    if (!client.value) return;
    client.value.sendKeyEvent(0, keysym);
  };
}

function uninstallKeyboard() {
  if (!keyboard.value) return;

  keyboard.value.onkeydown = keyboard.value.onkeyup = () => {
  };
}

function connect() {
  if (!displayEl.value) return;

  let tunnel;

  if (!window.WebSocket) {
    alert("WebSockets are not supported in this browser.");
    return;
  }

  tunnel = new Guacamole.WebSocketTunnel(wsUrl);

  if (client.value && display.value) {
    display.value.scale(1);
    uninstallKeyboard();
  }

  client.value = new Guacamole.Client(tunnel);

  clipboard = new Clipboard(client.value);
  clipboard.install();

  tunnel.onerror = status => {
    // eslint-disable-next-line no-console
    console.error(`Tunnel failed ${JSON.stringify(status)}`);
    connectionState.value = states.TUNNEL_ERROR;
  };

  tunnel.onstatechange = state => {
    console.log("Tunnel: " + state);
    switch (state) {
      // Connection is being established
      case Guacamole.Tunnel.State.CONNECTING:
        connectionState.value = states.CONNECTING;
        break;

      // Connection is established / no longer unstable
      case Guacamole.Tunnel.State.OPEN:
        connectionState.value = states.WAITING;
        break;

      // Connection is established but misbehaving
      case Guacamole.Tunnel.State.UNSTABLE:
        // TODO
        break;

      // Connection has closed
      case Guacamole.Tunnel.State.CLOSED:
        connectionState.value = states.CONNECTING;
        setTimeout(() => connect(), 1000);
        break;
    }
  };

  client.value.onstatechange = clientState => {
    console.log("Client: " + clientState);
    switch (clientState) {
      case 0:
        connectionState.value = states.IDLE;
        break;
      case 1:
        // connecting ignored for some reason?
        break;
      case 2:
        connectionState.value = states.WAITING;
        break;
      case 3:
        connectionState.value = states.CONNECTED;
        window.addEventListener("resize", resize);
        setTimeout(resize, 1000);
        if (!viewportEl.value) return;
        viewportEl.value.addEventListener("mouseenter", resize);

        if (client.value) {
          clipboard.setRemoteClipboard();
        }

        break;
      case 4:
        break;
      case 5:
        // disconnected, disconnecting
        break;
    }
  };

  client.value.onerror = error => {
    if (!client.value) return;

    client.value.disconnect();
    // eslint-disable-next-line no-console
    console.error(`Client error ${JSON.stringify(error)}`);
    errorMessage.value = error.message;
    connectionState.value = states.CLIENT_ERROR;
  };

  client.value.onsync = () => {
  };

  // Test for argument mutability whenever an argument value is received
  client.value.onargv = (stream, mimetype, name) => {
    if (mimetype !== "text/plain") return;

    const reader = new Guacamole.StringReader(stream);

    // Assemble received data into a single string
    let value = "";
    reader.ontext = text => value += text;

    // Test mutability once stream is finished, storing the current value for the argument only if it is mutable
    reader.onend = () => {
      if (!client.value) return;

      const stream = client.value.createArgumentValueStream("text/plain", name);
      stream.onack = status => {
        if (status.isError()) return;

        args.value[name] = value;
      };
    };
  };

  display.value = client.value.getDisplay();
  displayEl.value.appendChild(display.value.getElement());
  displayEl.value.addEventListener("contextmenu", e => {
    e.stopPropagation();
    if (e.preventDefault) {
      e.preventDefault();
    }
  });
  client.value.connect(`deployment=${deploymentId}&width=${window.innerWidth}&height=${window.innerHeight}`);

  mouse.value = new Guacamole.Mouse(displayEl.value);

  // Hide software cursor when we get an updated cursor image and set mouse cursor to it
  display.value.oncursor = (canvas, x, y) => {
    display.value?.showCursor(false);
    mouse.value?.setCursor(canvas, x, y);
  };

  // allows focusing on the display div so that keyboard doesn't always go to session
  displayEl.value.onclick = () => {
    if (displayEl.value) displayEl.value.focus();
  };

  keyboard.value = new Guacamole.Keyboard(displayEl.value);
  installKeyboard();

  mouse.value.onEach(["mousedown", "mouseup", "mousemove"], (e: Guacamole.Event) => {
    if (!client.value || !display.value) return;

    const state = (e as Guacamole.Mouse.Event).state;
    state.x = state.x / display.value.getScale();
    state.y = state.y / display.value.getScale();
    client.value.sendMouseState(state);
  });
}

function moveExpander(e: MouseEvent) {
  if (!expanderEl.value || !draggerEl.value) return;
  if (e.buttons !== 1) return;
  if (!expanderMoving.value) return;

  const rect = draggerEl.value.getBoundingClientRect();
  const middle = rect.height / 2;
  expanderOffset.value = Math.max(Math.min(window.innerHeight - expanderEl.value.clientHeight, e.clientY - middle), 0);
  expanderMoving.value = true;
}

function toggleFullscreen() {
  if (document.fullscreenElement !== null) {
    document.exitFullscreen();
  } else {
    document.documentElement.requestFullscreen();
    // @ts-ignore
    if (navigator.keyboard) {
      // @ts-ignore
      navigator.keyboard.lock(["Escape"]);
    }
  }
}

function toggleVolumeMuted() {
  volumeMuted.value = !volumeMuted.value;
  console.log(volumeMuted.value);
  // TODO
}

async function sendKeyCombo(keys: Keys) {
  if (!client.value) return;

  if (typeof keys === "string") {
    keys = keys.split("").map(c => c.charCodeAt(0));
  }

  currentlyTyping.value = true;
  for (let key of keys) {
    if (typeof key === "string") {
      key = key.charCodeAt(0);
    }
    client.value.sendKeyEvent(1, key);
  }

  await new Promise(resolve => setTimeout(resolve, 40));
  for (let key of keys) {
    if (typeof key === "string") {
      key = key.charCodeAt(0);
    }
    client.value.sendKeyEvent(0, key);
  }
  currentlyTyping.value = false;
}

async function sendKeySequence(keys: Keys) {
  if (!client.value) return;

  if (typeof keys === "string") {
    keys = keys.split("").map(c => c.charCodeAt(0));
  }

  currentlyTyping.value = true;
  for (let key of keys) {
    if (typeof key === "string") {
      key = key.charCodeAt(0);
    }
    client.value.sendKeyEvent(1, key);
    client.value.sendKeyEvent(0, key);
    await new Promise(resolve => setTimeout(resolve, 40));
  }
  currentlyTyping.value = false;
}

async function destroy(event: MouseEvent) {
  confirm.require({
    target: event.currentTarget as HTMLElement,
    message: "Are you sure you want to destroy this deployment?",
    rejectProps: {
      label: "Cancel",
      severity: "secondary",
      outlined: true
    },
    acceptProps: {
      label: "Destroy",
      severity: "danger"
    },
    accept: async () => {
      await deleteDeployment(deploymentId);
      router.push("/deployments");
    }
  });
}

function updateThumbnail(id: string) {
  const thumbnail = generateThumbnail();
  if (thumbnail === null) return;
  localStorage.setItem(`thumbnail:${id}`, thumbnail);
}

function generateThumbnail(maxHeight = 216): string | null {
  if (!displayEl.value) return null;

  const canvases = displayEl.value.getElementsByTagName("canvas");
  if (canvases.length === 0) {
    return null;
  }
  const displayCanvas = canvases[0];

  let width = displayCanvas.width;
  let height = displayCanvas.height;

  // Calculate dimensions
  if (height > maxHeight) {
    width = width * (maxHeight / height);
    height = maxHeight;
  }

  // Generate the resized thumbnail
  const resizeCanvas = document.createElement("canvas");
  resizeCanvas.width = width;
  resizeCanvas.height = height;
  const ctx = resizeCanvas.getContext("2d");
  if (ctx == null) {
    return null;
  }
  ctx.drawImage(displayCanvas, 0, 0, width, height);

  const data = resizeCanvas.toDataURL("image/webp");
  resizeCanvas.remove();
  return data;
}

</script>

<template>
  <div @mouseup="expanderMoving = false" @mousemove="moveExpander">
    <div class="deployment-sidebar" :class="{ 'expanded': sidebarExpanded }"
         v-if="connectionState === states.CONNECTED">
      <div class="flex justify-between">
        <RouterLink :to="`/deployments`">
          <Button label="Back" class="gap-1.5" text>
            <MdIcon :i="mdiArrowLeft" />
            Exit Session
          </Button>
        </RouterLink>
        <Button label="Back" class="gap-1.5" severity="danger" @click="destroy($event)" text>
          <MdIcon :i="mdiTrashCan" />
          Destroy
        </Button>
      </div>
      <hr class="mt-2 mb-4 opacity-20">
      <div class="flex justify-evenly">
        <Button label="Fullscreen" @click="toggleFullscreen" v-tooltip.bottom="'Toggle Fullscreen'">
          <MdIcon :i="mdiFullscreen" />
        </Button>
        <Button label="Take Screenshot" @click="downloadScreenshot" v-tooltip.bottom="'Take Screenshot'">
          <MdIcon :i="mdiCamera" />
        </Button>
        <Button label="Mute Volume" @click="toggleVolumeMuted" v-tooltip.bottom="'Mute Volume'">
          <MdIcon v-if="volumeMuted" :i="mdiVolumeHigh" />
          <MdIcon v-else :i="mdiVolumeOff" />
        </Button>
        <Button label="Clipboard Sharing" v-tooltip.bottom="'Clipboard Sharing'">
          <MdIcon :i="mdiClipboardOutline" />
        </Button>
      </div>
      <hr class="mt-4 mb-4 opacity-20">
      <Accordion :value="['0']" multiple>
        <AccordionTab value="0">
          <template #header>
            Clipboard
          </template>
          <template #default>
            <div><Textarea type="text" v-model="clipboardText" class="w-full" /></div>
            <Button label=" Copy" @click="copyClipboard"></Button>
            <Button label="Paste" @click="pasteClipboard"></Button>
            <Button label="Type" @click="typeClipboardText" :disabled="currentlyTyping || !clipboardText"></Button>
          </template>
        </AccordionTab>
        <AccordionTab value="1">
          <template #header>
            Keyboard
          </template>
          <template #default>
            <div class="flex gap-2">
              <Dropdown v-model="selectedKeyCombo" :options="keyCombos" optionLabel="name"
                        placeholder="Select a Key Combo" class="w-full md:w-14rem" />
              <Button label="Send" @click="sendKeyCombo(selectedKeyCombo.value);" :disabled="currentlyTyping"></Button>
            </div>
          </template>
        </AccordionTab>
        <AccordionTab value="2">
          <template #header>
            Header incididunt
          </template>
          <template #default>
            asdf
          </template>
        </AccordionTab>
      </Accordion>
    </div>
    <div class="expander" :style="{ 'top': expanderOffset + 'px' }" :class="{ 'expanded': sidebarExpanded }"
         ref="expanderEl" v-if="connectionState === states.CONNECTED">
      <div class="dragger" @mousedown="expanderMoving = true" ref="draggerEl">
        <MdIcon :i="mdiDrag" />
      </div>
      <div @click="sidebarExpanded = !sidebarExpanded" class="cursor-pointer">
        <div v-if="sidebarExpanded">
          <MdIcon :i="mdiChevronLeft" />
        </div>
        <div v-else>
          <MdIcon :i="mdiChevronRight" />
        </div>
      </div>
    </div>

    <div class="connection-status-container" v-if="connectionState !== states.CONNECTED">
      <div class="connection-status">
        <div class="text-2xl">{{ connectionDescription }}</div>
        <ProgressBar mode="indeterminate" style="height: 0.5rem;"
                     v-if="connectionState === states.CONNECTING || connectionState === states.WAITING" class="mt-2" />
        <div v-if="errorMessage" class="mt-2">{{ errorMessage }}</div>
      </div>
    </div>

    <div class="viewport" ref="viewportEl" @click="() => { if (sidebarExpanded) { sidebarExpanded = false; } }">
      <div ref="displayEl" @mouseup="expanderMoving = false" class="display" tabindex="0"></div>
    </div>
  </div>
</template>

<style>
html,
body,
.viewport {
  height: 100vh;
  width: 100vw;
  overflow: hidden;
}
</style>

<style scoped>
.viewport > div {
  outline: none;
  border: none;
}

.expander {
  position: absolute;
  z-index: 101;
  padding: 0.2rem 0;
  left: 0;
  background-color: rgba(39, 39, 39, 0.9);
  width: 1.8rem;
  text-align: center;
  border-top-right-radius: 0.5rem;
  border-bottom-right-radius: 0.5rem;
  user-select: none;
  transition: left 0.2s;
}

.expander.expanded {
  left: 25rem;
}

.dragger {
  cursor: move;
}

.deployment-sidebar {
  position: absolute;
  top: 0;
  left: -25rem;
  height: 100%;
  width: 25rem;
  background-color: rgba(39, 39, 39, 0.9);
  z-index: 101;
  transition: left 0.2s;
  padding: 1rem
}

.deployment-sidebar.expanded {
  left: 0;
}

.connection-status-container {
  position: absolute;
  height: 100vh;
  width: 100vw;
  z-index: 101;
  background-color: rgba(0, 0, 0, 0.5);
}

.connection-status {
  position: absolute;
  z-index: 101;
  left: 50%;
  top: 50%;
  transform: translate(-50%, -50%);
  background-color: rgba(0, 0, 0, 0.9);
  padding: 1rem;
  border-radius: 0.5rem;
}
</style>