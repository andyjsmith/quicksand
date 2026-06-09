<script lang="ts" setup>
import { api } from "@/api/api.ts";
import { API_HOST, API_PATH } from "@/api/constants.ts";
import MdIcon from "@/components/MdIcon.vue";
import Clipboard from "@/guac/clipboard";
import states from "@/guac/states";
import type { Deployment } from "@/models";
import { useMessagesStore } from "@/stores/messages.ts";
import {
  mdiArrowLeft,
  mdiCamera,
  mdiChevronLeft,
  mdiChevronRight,
  mdiClipboardOutline,
  mdiDrag,
  mdiFullscreen,
  mdiKeyboardOutline,
  mdiTimerSand,
  mdiTrashCan,
  mdiVolumeHigh,
  mdiVolumeOff
} from "@mdi/js";
import Guacamole from "guacamole-common-js";
import Accordion from "primevue/accordion";
import Button from "primevue/button";
import ProgressBar from "primevue/progressbar";
import Textarea from "primevue/textarea";
import { useConfirm } from "primevue/useconfirm";
import { computed, onMounted, onUnmounted, ref } from "vue";
import { useRoute, useRouter } from "vue-router";

const route = useRoute();
const router = useRouter();
const confirm = useConfirm();
const messages = useMessagesStore();

const deploymentId = Array.isArray(route.params.id) ? route.params.id[0] : route.params.id;
const deployment = ref<Deployment | undefined>();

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

let clipboard: Clipboard | undefined;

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

  // Remove the global clipboard listeners so they don't keep firing (and
  // triggering clipboard reads) on other screens after we navigate away.
  clipboard?.uninstall();

  clearInterval(thumbnailInterval);
});

onMounted(async () => {
  // Get deployment
  deployment.value = await api.deployment.get(deploymentId);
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
  if (!client.value || !clipboard) return;

  clipboard.cache = {
    type: "text/plain",
    data: clipboardText.value
  };
  clipboard.setRemoteClipboard();
}

function copyClipboard() {
  if (clipboard?.cache && typeof clipboard.cache.data === "string") {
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

  const pixelDensity = window.devicePixelRatio || 1;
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

  if (!window.WebSocket) {
    alert("WebSockets are not supported in this browser.");
    return;
  }

  const tunnel = new Guacamole.WebSocketTunnel(wsUrl);

  if (client.value && display.value) {
    display.value.scale(1);
    uninstallKeyboard();
  }

  client.value = new Guacamole.Client(tunnel);

  // Tear down any previous clipboard (e.g. on tunnel reconnect) before
  // installing a new one, otherwise its global listeners stack up.
  clipboard?.uninstall();
  clipboard = new Clipboard(client.value);
  clipboard.install();

  tunnel.onerror = status => {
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
          clipboard?.setRemoteClipboard();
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
    // @ts-expect-error keyboard is added to navigator by Guac
    if (navigator.keyboard) {
      // @ts-expect-error keyboard is added to navigator by Guac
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
      await api.deployment.remove(deploymentId);
      await router.push("/deployments");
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
  <div @mousemove="moveExpander" @mouseup="expanderMoving = false">
    <aside
      v-if="connectionState === states.CONNECTED" :class="{ 'expanded': sidebarExpanded }"
      class="deployment-sidebar">
      <!-- Header -->
      <header class="sidebar-header">
        <div class="flex items-center gap-3">
          <div v-if="deployment?.template_icon" class="session-icon">
            <img :src="deployment.template_icon" alt="Template icon" />
          </div>
          <div class="min-w-0">
            <div class="truncate font-semibold text-base leading-tight">{{ deployment?.name ?? "Session" }}</div>
            <div class="truncate text-xs opacity-60">{{ deployment?.template_name }}</div>
          </div>
        </div>
        <div class="status-pill">
          <span class="status-dot"></span>
          Connected
        </div>
      </header>

      <!-- Scrollable content -->
      <div class="sidebar-content">
        <div class="quick-actions">
          <button v-tooltip.bottom="'Toggle Fullscreen'" class="action-tile" @click="toggleFullscreen">
            <MdIcon :i="mdiFullscreen" size="1.4lh" />
            <span>Fullscreen</span>
          </button>
          <button v-tooltip.bottom="'Take Screenshot'" class="action-tile" @click="downloadScreenshot">
            <MdIcon :i="mdiCamera" size="1.4lh" />
            <span>Screenshot</span>
          </button>
          <button
            v-tooltip.bottom="volumeMuted ? 'Unmute Volume' : 'Mute Volume'"
            :class="{ 'is-active': volumeMuted }" class="action-tile" @click="toggleVolumeMuted">
            <MdIcon :i="volumeMuted ? mdiVolumeOff : mdiVolumeHigh" size="1.4lh" />
            <span>{{ volumeMuted ? "Muted" : "Sound" }}</span>
          </button>
        </div>

        <Accordion :value="['0']" multiple>
          <AccordionPanel value="0">
            <AccordionHeader>
              <span class="accordion-title">
                <MdIcon :i="mdiClipboardOutline" size="1.1lh" />
                Clipboard
              </span>
            </AccordionHeader>
            <AccordionContent>
              <Textarea
                v-model="clipboardText" auto-resize class="w-full" rows="3"
                placeholder="Shared clipboard text…" />
              <div class="grid grid-cols-3 gap-2 mt-2">
                <Button label="Copy" severity="secondary" size="small" @click="copyClipboard" />
                <Button label="Paste" severity="secondary" size="small" @click="pasteClipboard" />
                <Button
                  :disabled="currentlyTyping || !clipboardText" label="Type" size="small"
                  @click="typeClipboardText" />
              </div>
              <p class="hint">Copy/Paste syncs the remote clipboard. Type sends the text as keystrokes.</p>
            </AccordionContent>
          </AccordionPanel>
          <AccordionPanel value="1">
            <AccordionHeader>
              <span class="accordion-title">
                <MdIcon :i="mdiKeyboardOutline" size="1.1lh" />
                Keyboard
              </span>
            </AccordionHeader>
            <AccordionContent>
              <div class="flex gap-2">
                <Select
                  v-model="selectedKeyCombo" :options="keyCombos" class="flex-1" option-label="name"
                  placeholder="Select a key combo" />
                <Button
                  :disabled="currentlyTyping" label="Send"
                  @click="sendKeyCombo(selectedKeyCombo.value);" />
              </div>
              <p class="hint">Sends a key combination the browser would otherwise intercept.</p>
            </AccordionContent>
          </AccordionPanel>
        </Accordion>
      </div>

      <!-- Footer -->
      <footer class="sidebar-footer">
        <RouterLink class="flex-1" to="/deployments">
          <Button class="w-full gap-1.5" severity="secondary">
            <MdIcon :i="mdiArrowLeft" size="1lh" />
            Exit Session
          </Button>
        </RouterLink>
        <Button v-tooltip.top="'Destroy Deployment'" severity="danger" outlined @click="destroy($event)">
          <MdIcon :i="mdiTrashCan" size="1lh" />
        </Button>
      </footer>
    </aside>

    <div
      v-if="connectionState === states.CONNECTED" ref="expanderEl" :class="{ 'expanded': sidebarExpanded }"
      :style="{ 'top': expanderOffset + 'px' }" class="expander">
      <div ref="draggerEl" v-tooltip.right="'Drag to reposition'" class="dragger" @mousedown="expanderMoving = true">
        <MdIcon :i="mdiDrag" />
      </div>
      <button class="expander-toggle" @click="sidebarExpanded = !sidebarExpanded">
        <MdIcon :i="sidebarExpanded ? mdiChevronLeft : mdiChevronRight" />
      </button>
    </div>

    <div v-if="connectionState !== states.CONNECTED" class="connection-status-container">
      <div class="connection-status">
        <div class="status-spinner" :class="{ 'is-error': connectionState === states.CLIENT_ERROR || connectionState === states.TUNNEL_ERROR }">
          <MdIcon :i="mdiTimerSand" size="2lh" />
        </div>
        <div class="text-xl font-semibold">{{ connectionDescription }}</div>
        <ProgressBar
          v-if="connectionState === states.CONNECTING || connectionState === states.WAITING"
          class="w-full mt-1" mode="indeterminate" style="height: 0.35rem;" />
        <div v-if="errorMessage" class="text-sm opacity-70 text-center">{{ errorMessage }}</div>
      </div>
    </div>

    <div ref="viewportEl" class="viewport" @click="() => { if (sidebarExpanded) { sidebarExpanded = false; } }">
      <div ref="displayEl" class="display" tabindex="0" @mouseup="expanderMoving = false"></div>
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
.viewport>div {
  outline: none;
  border: none;
}

/* ---------- Sidebar ---------- */
.deployment-sidebar {
  position: absolute;
  top: 0;
  left: -23rem;
  display: flex;
  flex-direction: column;
  height: 100%;
  width: 23rem;
  z-index: 101;
  background-color: color-mix(in srgb, var(--p-content-background), transparent 8%);
  backdrop-filter: blur(16px);
  border-right: 1px solid var(--p-content-border-color);
  box-shadow: 0 0 40px rgba(0, 0, 0, 0.45);
  transition: left 0.2s ease;
}

.deployment-sidebar.expanded {
  left: 0;
}

.sidebar-header {
  padding: 1rem;
  border-bottom: 1px solid var(--p-content-border-color);
}

.session-icon {
  flex: 0 0 auto;
  height: 2.5rem;
  width: 2.5rem;
  display: flex;
  align-items: center;
  justify-content: center;
}

.session-icon img {
  height: 100%;
  width: 100%;
  object-fit: contain;
}

.status-pill {
  display: inline-flex;
  align-items: center;
  gap: 0.4rem;
  margin-top: 0.75rem;
  padding: 0.2rem 0.6rem;
  border-radius: 999px;
  font-size: 0.72rem;
  font-weight: 600;
  letter-spacing: 0.02em;
  color: var(--p-green-400, #4ade80);
  background-color: color-mix(in srgb, var(--p-green-400, #4ade80), transparent 88%);
}

.status-dot {
  height: 0.5rem;
  width: 0.5rem;
  border-radius: 999px;
  background-color: currentColor;
  box-shadow: 0 0 0 0 currentColor;
  animation: status-pulse 2s infinite;
}

@keyframes status-pulse {
  0% { box-shadow: 0 0 0 0 color-mix(in srgb, currentColor, transparent 30%); }
  70% { box-shadow: 0 0 0 0.4rem transparent; }
  100% { box-shadow: 0 0 0 0 transparent; }
}

.sidebar-content {
  flex: 1 1 auto;
  overflow-y: auto;
  padding: 1rem;
}

/* ---------- Quick actions ---------- */
.quick-actions {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: 0.5rem;
  margin-bottom: 1.25rem;
}

.action-tile {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.35rem;
  padding: 0.75rem 0.25rem;
  border-radius: 0.7rem;
  border: 1px solid var(--p-content-border-color);
  background-color: transparent;
  color: var(--p-text-color);
  font-size: 0.72rem;
  cursor: pointer;
  transition: background-color 0.15s, border-color 0.15s, color 0.15s;
}

.action-tile:hover {
  background-color: var(--p-highlight-background);
  border-color: transparent;
}

.action-tile.is-active {
  color: var(--p-primary-color);
  border-color: color-mix(in srgb, var(--p-primary-color), transparent 60%);
}

/* ---------- Accordion ---------- */
.accordion-title {
  display: inline-flex;
  align-items: center;
  gap: 0.5rem;
}

.deployment-sidebar :deep(.p-accordionpanel) {
  border: none;
}

.deployment-sidebar :deep(.p-accordionheader) {
  padding: 0.6rem 0.25rem;
  font-weight: 600;
}

.deployment-sidebar :deep(.p-accordioncontent-content) {
  padding: 0.25rem 0.25rem 0.75rem;
  background: transparent;
}

.hint {
  margin: 0.6rem 0 0;
  font-size: 0.7rem;
  line-height: 1.3;
  opacity: 0.55;
}

/* ---------- Footer ---------- */
.sidebar-footer {
  display: flex;
  gap: 0.5rem;
  padding: 1rem;
  border-top: 1px solid var(--p-content-border-color);
}

/* ---------- Expander tab ---------- */
.expander {
  position: absolute;
  z-index: 101;
  left: 0;
  display: flex;
  flex-direction: column;
  align-items: center;
  padding: 0.35rem 0;
  width: 1.9rem;
  background-color: color-mix(in srgb, var(--p-content-background), transparent 8%);
  backdrop-filter: blur(16px);
  border: 1px solid var(--p-content-border-color);
  border-left: none;
  border-top-right-radius: 0.6rem;
  border-bottom-right-radius: 0.6rem;
  user-select: none;
  transition: left 0.2s ease;
}

.expander.expanded {
  left: 23rem;
}

.dragger {
  cursor: move;
  opacity: 0.5;
  transition: opacity 0.15s;
}

.dragger:hover {
  opacity: 1;
}

.expander-toggle {
  display: flex;
  align-items: center;
  justify-content: center;
  margin-top: 0.15rem;
  padding: 0.15rem 0;
  width: 100%;
  border: none;
  background: transparent;
  color: var(--p-text-color);
  cursor: pointer;
  transition: color 0.15s;
}

.expander-toggle:hover {
  color: var(--p-primary-color);
}

/* ---------- Connection status overlay ---------- */
.connection-status-container {
  position: absolute;
  inset: 0;
  z-index: 101;
  display: flex;
  align-items: center;
  justify-content: center;
  background-color: rgba(0, 0, 0, 0.55);
  backdrop-filter: blur(4px);
}

.connection-status {
  display: flex;
  flex-direction: column;
  align-items: center;
  gap: 0.75rem;
  min-width: 18rem;
  max-width: 90vw;
  padding: 2rem;
  border: 1px solid var(--p-content-border-color);
  border-radius: 0.75rem;
  background-color: var(--p-content-background);
  box-shadow: 0 10px 40px rgba(0, 0, 0, 0.5);
}

.status-spinner {
  color: var(--p-primary-color);
  animation: status-spin 2.4s ease-in-out infinite;
}

.status-spinner.is-error {
  color: var(--p-red-400, #f87171);
  animation: none;
}

@keyframes status-spin {
  0% { transform: rotate(0deg); }
  50% { transform: rotate(180deg); }
  100% { transform: rotate(360deg); }
}
</style>