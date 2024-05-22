<script setup lang="ts">
import MdIcon from '@/components/MdIcon.vue';
import Clipboard from '@/guac/clipboard';
import states from '@/guac/states';
import { mdiChevronLeft, mdiChevronRight, mdiDrag } from '@mdi/js';
import Guacamole from 'guacamole-common-js';
import Button from 'primevue/button';
import ProgressBar from 'primevue/progressbar';
import Textarea from 'primevue/textarea';
import { computed, onMounted, onUnmounted, ref } from 'vue';
import { useRoute } from 'vue-router';

const route = useRoute();
const deploymentID = route.params.id;

const wsUrl = `ws://${location.host}/api/v1/guac/tunnel`

const clipboardText = ref("");
const display = ref<Guacamole.Display | null>(null);
const client = ref<Guacamole.Client | null>(null);
const keyboard = ref<Guacamole.Keyboard | null>(null);
const mouse = ref<Guacamole.Mouse | null>(null);
const connectionState = ref(states.IDLE);
const errorMessage = ref<string | undefined>('');
const args = ref<{ [k: string]: string }>({});
const displayEl = ref<HTMLDivElement | null>(null);
const viewportEl = ref<HTMLDivElement | null>(null);
// &enable-menu-animations=true

const expanderEl = ref<HTMLDivElement | null>(null);
const draggerEl = ref<HTMLDivElement | null>(null);
const expanderOffset = ref(200);
const expanderMoving = ref(false);
const sidebarExpanded = ref(false);

let clipboard: Clipboard;

const connectionDescription = computed<string>(() => {
	switch (connectionState.value) {
		case states.CONNECTING:
		case states.WAITING:
			return 'Connecting';
		case states.CLIENT_ERROR:
			return 'An error occurred when trying to connect.';
		case states.TUNNEL_ERROR:
			return 'Tunnel error';
		case states.DISCONNECTED:
			return 'Disconnected';
		case states.IDLE:
			return 'Idle';
	}
	return "";
});

onUnmounted(() => {
	if (client.value) {
		client.value.disconnect();
	}
});

onMounted(async () => {
	connect();
});

function downloadDataUrl(url: string, filename: string) {
	const link = document.createElement("a");
	link.setAttribute('download', filename);
	link.href = url;
	document.body.appendChild(link);
	link.click();
	link.remove();
}

function downloadScreenshot() {
	if (!displayEl.value) return;
	const canvas = displayEl.value.getElementsByTagName("canvas")[0]
	downloadDataUrl(canvas.toDataURL(), `screenshot-${(new Date()).toISOString()}.png`);
}

function typeClipboardText() {
	if (!client.value) return;

	for (const c of clipboardText.value) {
		client.value.sendKeyEvent(1, c.charCodeAt(0))
		client.value.sendKeyEvent(0, c.charCodeAt(0))
	}
}
function pasteClipboard() {
	if (!client.value) return;

	clipboard.cache = {
		type: 'text/plain',
		data: clipboardText.value
	}
	clipboard.setRemoteClipboard();
}

function copyClipboard() {
	if (clipboard.cache && typeof clipboard.cache.data === 'string') {
		clipboardText.value = clipboard.cache.data;
	}
}

function resize() {
	if (!client.value || !display.value) return;

	const elm = viewportEl.value;
	if (!elm || !elm.offsetWidth) {
		// resize is being called on the hidden window
		return
	}

	let pixelDensity = window.devicePixelRatio || 1;
	const width = elm.clientWidth * pixelDensity
	const height = elm.clientHeight * pixelDensity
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

	keyboard.value.onkeydown = keyboard.value.onkeyup = () => { }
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
		display.value.scale(1)
		uninstallKeyboard()
	}

	client.value = new Guacamole.Client(tunnel);

	clipboard = new Clipboard(client.value);
	clipboard.install();

	tunnel.onerror = status => {
		// eslint-disable-next-line no-console
		console.error(`Tunnel failed ${JSON.stringify(status)}`)
		connectionState.value = states.TUNNEL_ERROR
	}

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
				connectionState.value = states.DISCONNECTED;
				break;
		}
	}

	client.value.onstatechange = clientState => {
		console.log("Client: " + clientState);
		switch (clientState) {
			case 0:
				connectionState.value = states.IDLE
				break
			case 1:
				// connecting ignored for some reason?
				break
			case 2:
				connectionState.value = states.WAITING
				break
			case 3:
				connectionState.value = states.CONNECTED
				window.addEventListener('resize', resize);
				setTimeout(resize, 1000);
				if (!viewportEl.value) {
					console.log("ERROR NO VIEWPORTEL");
					return;
				}
				viewportEl.value.addEventListener('mouseenter', resize)

				if (client.value) {
					clipboard.setRemoteClipboard();
				}

				break
			case 4:
				break
			case 5:
				// disconnected, disconnecting
				break
		}
	}

	client.value.onerror = error => {
		if (!client.value) return;

		client.value.disconnect()
		// eslint-disable-next-line no-console
		console.error(`Client error ${JSON.stringify(error)}`)
		errorMessage.value = error.message;
		connectionState.value = states.CLIENT_ERROR;
	}

	client.value.onsync = () => {
	}

	// Test for argument mutability whenever an argument value is received
	client.value.onargv = (stream, mimetype, name) => {
		if (mimetype !== 'text/plain') return;

		const reader = new Guacamole.StringReader(stream);

		// Assemble received data into a single string
		let value = '';
		reader.ontext = text => value += text;

		// Test mutability once stream is finished, storing the current value for the argument only if it is mutable
		reader.onend = () => {
			if (!client.value) return;

			const stream = client.value.createArgumentValueStream('text/plain', name)
			stream.onack = status => {
				if (status.isError()) return;

				args.value[name] = value
			}
		};
	}

	display.value = client.value.getDisplay()
	displayEl.value.appendChild(display.value.getElement());
	displayEl.value.addEventListener('contextmenu', e => {
		e.stopPropagation();
		if (e.preventDefault) {
			e.preventDefault();
		}
	})
	client.value.connect(`deployment=${deploymentID}&width=${window.innerWidth}&height=${window.innerHeight}`);

	mouse.value = new Guacamole.Mouse(displayEl.value);

	// Hide software cursor when we get an updated cursor image and set mouse cursor to it
	display.value.oncursor = (canvas, x, y) => {
		display.value?.showCursor(false);
		mouse.value?.setCursor(canvas, x, y);
	}

	// allows focusing on the display div so that keyboard doesn't always go to session
	displayEl.value.onclick = () => {
		if (displayEl.value) displayEl.value.focus();
	}

	keyboard.value = new Guacamole.Keyboard(displayEl.value);
	installKeyboard();

	mouse.value.onEach(["mousedown", "mouseup", "mousemove"], (e: Guacamole.Event) => {
		if (!client.value || !display.value) return;

		const state = (e as Guacamole.Mouse.Event).state;
		state.x = state.x / display.value.getScale();
		state.y = state.y / display.value.getScale();
		client.value.sendMouseState(state);
	})

	// setTimeout(() => {
	// 	resize()
	// 	displayEl.value.focus()
	// }, 1000); // $nextTick wasn't enough
}

function moveExpander(e: MouseEvent) {
	if (!expanderEl.value || !draggerEl.value) return;
	if (e.buttons !== 1) return;
	if (!expanderMoving.value) return;

	const rect = draggerEl.value.getBoundingClientRect();
	const middle = rect.height / 2;
	const offset = Math.max(Math.min(window.innerHeight - expanderEl.value.clientHeight, e.clientY - middle), 0);
	expanderOffset.value = offset;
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
			navigator.keyboard.lock(['Escape']);
		}
	}
}

function sendCtrlAltDel() {
	if (!client.value) return;
	client.value.sendKeyEvent(1, 0xFFE3);
	client.value.sendKeyEvent(1, 0xFFE9);
	client.value.sendKeyEvent(1, 0xFFFF);
	client.value.sendKeyEvent(0, 0xFFE3);
	client.value.sendKeyEvent(0, 0xFFE9);
	client.value.sendKeyEvent(0, 0xFFFF);
}

</script>

<template>
	<div @mouseup="expanderMoving = false" @mousemove="moveExpander">
		<div class="deployment-sidebar" :class="{ 'expanded': sidebarExpanded }" v-if="connectionState === states.CONNECTED">
			Options
			<Button label="Fullscreen" @click="toggleFullscreen"></Button>
			<Button label="Ctrl-Alt-Del" @click="sendCtrlAltDel"></Button>
			<Button label="Screenshot" @click="downloadScreenshot"></Button>
			Exit
			Delete session
			<div><Textarea type="text" v-model="clipboardText" class="w-full" /></div>
			<Button label=" Copy" @click="copyClipboard"></Button>
			<Button label="Paste" @click="pasteClipboard"></Button>
			<Button label="Type" @click="typeClipboardText"></Button>
		</div>
		<div class="expander" :style="{ 'top': expanderOffset + 'px' }" :class="{ 'expanded': sidebarExpanded }" ref="expanderEl" v-if="connectionState === states.CONNECTED">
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
				<ProgressBar mode="indeterminate" style="height: 0.5rem;" v-if="connectionState === states.CONNECTING || connectionState === states.WAITING" class="mt-2" />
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
.viewport>div {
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
	left: 0rem;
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