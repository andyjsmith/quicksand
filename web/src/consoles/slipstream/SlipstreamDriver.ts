import { Emitter } from '../emitter'
import { sendKeyCombo, typeWithKeys } from '../keyboard'
import { DisplayLayout, websocketURL } from '../layout'
import type {
  AudioSettings,
  AudioStatus,
  ConnectOptions,
  ConsoleCapabilities,
  ConsoleDriver,
  ConsoleEvents,
  ConsoleSession,
  ConsoleStatus,
  DisplaySize,
  ScaleMode,
  VideoSettings,
} from '../types'
import { defaultVideoSettings } from '../types'
import { watchClipboardRead } from '../clipboard'
import { GuestResizer } from '../guestResize'
import { interceptPaste } from '../paste'
import { cursorStyle } from './client/cursor.ts'
import { linuxKey } from './client/keys.ts'
import { Painter } from './client/painter.ts'
import { Player } from './client/player.ts'
import { Close, MAX_CLIPBOARD, PROTOCOL_VERSION, type ClientMessage, type MouseButton, type Settings } from './client/protocol.ts'
import type { FromWorker, ToWorker } from './client/worker.ts'

/** Pictures per second until the screen's own rate is known, and at least. */
const MIN_FPS = 60
const MAX_FPS = 240

// Lets the text reach the guest before the V keystroke makes it paste.
const PASTE_KEY_DELAY_MS = 50

/** MouseEvent.button to Slipstream's. */
const BUTTONS: MouseButton[] = ['left', 'middle', 'right', 'back', 'forward']

/** What a wheel notch is in Slipstream, and in browsers that count in pixels or lines. */
const NOTCH = 120
const NOTCH_PIXELS = 100
const NOTCH_LINES = 3

/**
 * A Slipstream console: H.264 video decoded by the browser, with exact pixels
 * for what stands still.
 */
export class SlipstreamDriver implements ConsoleDriver {
  readonly protocol = 'slipstream' as const
  capabilities: ConsoleCapabilities = {
    scaleModes: ['remote', 'fit', 'none'],
    // Usually the Quicksand agent shares it instead: see ConsoleSession.clipboard.
    clipboardSync: false,
    clipboardSend: false,
    audio: true,
    keyCombos: true,
    typeText: true,
  }

  private events = new Emitter<ConsoleEvents>()
  private worker?: Worker
  private canvas?: HTMLCanvasElement
  private painter?: Painter
  private layout?: DisplayLayout
  private connected = false
  /** The computer at the other end. */
  private host = ''
  private scaleMode: ScaleMode = 'fit'
  private resizer: GuestResizer
  private resizeObserver?: ResizeObserver
  private stopInput = new AbortController()
  private video: VideoSettings = defaultVideoSettings
  /** Pictures per second when it's up to us. */
  private fps = MIN_FPS
  private audio: AudioSettings = { muted: false, volume: 1 }
  private player?: Player
  private audioStatus: AudioStatus = 'idle'
  private clipboardSharing = true
  /** The browser lets us read the clipboard without asking (Chromium, once granted). */
  private canReadClipboard = false
  /** The text both sides have, which needn't be sent again. */
  private clipboardText = ''
  /** Parts of a wheel unit not sent yet. */
  private wheel = { x: 0, y: 0 }

  constructor() {
    this.resizer = this.ownResizer()
  }

  on<K extends keyof ConsoleEvents>(event: K, handler: (payload: ConsoleEvents[K]) => void) {
    return this.events.on(event, handler)
  }

  connect(container: HTMLElement, session: ConsoleSession, options: ConnectOptions): void {
    this.scaleMode = options.scaleMode
    this.audio = options.audio
    this.video = options.video
    this.setStatus('connecting')
    const missing = unsupported()
    if (missing) {
      this.setStatus('error', missing)
      return
    }

    const canvas = document.createElement('canvas')
    canvas.tabIndex = 0
    canvas.style.display = 'block'
    canvas.style.touchAction = 'none'
    this.canvas = canvas
    this.painter = new Painter(canvas)
    this.layout = new DisplayLayout(container, canvas, (size) => this.events.emit('resolution', size))
    this.layout.setMode(this.scaleMode)
    this.listen(canvas)
    this.resizeObserver = new ResizeObserver(() => this.requestGuestSize())
    this.resizeObserver.observe(container)

    const worker = new Worker(new URL('./client/worker.ts', import.meta.url), { type: 'module' })
    this.worker = worker
    worker.onmessage = (e: MessageEvent<FromWorker>) => this.worker === worker && this.receive(e.data)
    worker.onerror = () => this.worker === worker && this.end(Close.error, "Couldn't start the Slipstream client", false)
    worker.postMessage({ type: 'start', url: websocketURL(session.path), settings: this.settings() } satisfies ToWorker)
    this.followRefreshRate()
    if (session.clipboard) this.shareClipboard(container)
    // Browsers block sound until the user has done something on the page.
    const unblock = () => this.audioStatus === 'blocked' && this.resumeAudio()
    const { signal } = this.stopInput
    window.addEventListener('pointerdown', unblock, { capture: true, signal })
    window.addEventListener('keydown', unblock, { capture: true, signal })
    if (options.resizeGuest) this.setGuestResize(options.resizeGuest, options.preferResizeGuest ?? false)
  }

  disconnect(): void {
    this.stop()
    this.layout?.destroy()
    this.layout = undefined
    this.canvas = undefined
    this.setStatus('disconnected')
    this.events.clear()
  }

  focus(): void {
    this.canvas?.focus({ preventScroll: true })
  }

  snapshot(): HTMLCanvasElement | null {
    return this.connected ? (this.canvas ?? null) : null
  }

  sendKeys(codes: string[]): Promise<void> {
    return sendKeyCombo(this.sendKey, codes)
  }

  typeText(text: string): Promise<{ skipped: string[] }> {
    return typeWithKeys(this.sendKey, text)
  }

  async sendClipboard(text: string): Promise<void> {
    if (new TextEncoder().encode(text).length > MAX_CLIPBOARD) throw new Error('That is too much text for the clipboard')
    this.clipboardText = text
    this.send({ type: 'clipboard', text })
  }

  setClipboardSharing(on: boolean): void {
    this.clipboardSharing = on
  }

  setGuestResize(resize: (size: DisplaySize) => Promise<unknown>, prefer: boolean): void {
    if (!prefer) return
    this.resizer.stop()
    this.resizer = new GuestResizer(resize, () => {
      this.resizer = this.ownResizer()
      this.requestGuestSize(0)
    })
    this.requestGuestSize(0)
  }

  /** Resizes by telling the VM the size of its monitor, which its desktop may follow. */
  private ownResizer(): GuestResizer {
    return new GuestResizer(
      async ({ width, height }) => this.send({ type: 'resize', width, height }),
      () => {},
    )
  }

  setScaleMode(mode: ScaleMode): void {
    this.scaleMode = mode
    this.layout?.setMode(mode)
    this.resizer.reset()
    this.requestGuestSize(0)
  }

  setAudio(settings: AudioSettings): void {
    const toggled = settings.muted !== this.audio.muted
    this.audio = settings
    this.player?.setVolume(settings.muted ? 0 : settings.volume)
    if (toggled) this.sendSettings()
  }

  setVideo(settings: VideoSettings): void {
    this.video = settings
    this.sendSettings()
  }

  resumeAudio(): void {
    this.player?.resume()
  }

  /** Muted sound isn't sent at all. */
  private settings(): Settings {
    return { ...this.video, fps: this.video.fps || this.fps, audio: !this.audio.muted }
  }

  private sendSettings(): void {
    this.send({ type: 'settings', settings: this.settings() })
  }

  /** Asks for as many pictures as this screen shows, which also makes each come sooner. */
  private async followRefreshRate(): Promise<void> {
    const rate = await refreshRate()
    if (!rate) return
    this.fps = Math.min(MAX_FPS, Math.max(MIN_FPS, rate))
    this.sendSettings()
  }

  /** Shares the clipboard over the connection. The guest needs spice-vdagent for it. */
  private shareClipboard(container: HTMLElement): void {
    this.capabilities = { ...this.capabilities, clipboardSync: true, clipboardSend: true }
    this.events.emit('capabilities', this.capabilities)
    const { signal } = this.stopInput
    signal.addEventListener('abort', watchClipboardRead((state) => (this.canReadClipboard = state === 'granted')))
    const stop = interceptPaste(container, {
      active: () => this.connected && this.clipboardSharing,
      deliver: async (text) => {
        await this.sendClipboard(text)
        await new Promise((resolve) => setTimeout(resolve, PASTE_KEY_DELAY_MS))
      },
      sendKeys: (codes) => this.sendKeys(codes),
    })
    signal.addEventListener('abort', stop)
    // Where that never asks the user, text copied elsewhere is there right away.
    container.addEventListener(
      'focusin',
      async () => {
        if (!this.canReadClipboard || !this.clipboardSharing) return
        const text = await navigator.clipboard.readText().catch(() => '')
        if (text && text !== this.clipboardText) await this.sendClipboard(text).catch(() => {})
      },
      { signal },
    )
  }

  private setAudioStatus(status: AudioStatus): void {
    this.audioStatus = status
    this.events.emit('audio', { status })
  }

  private receive(m: FromWorker): void {
    switch (m.type) {
      case 'connected':
        this.connected = true
        this.host = m.host
        this.setStatus('connected')
        // They may have changed since the worker was given them.
        this.sendSettings()
        this.requestGuestSize(0)
        break
      case 'paint': {
        const { seq, width, height } = m.paint
        if (this.painter?.paint(m.paint)) this.layout?.setDisplaySize({ width, height })
        this.worker?.postMessage({ type: 'shown', seq } satisfies ToWorker)
        break
      }
      case 'stats': {
        const { pictures, bytes, delay } = m.stats
        this.events.emit('details', [
          { label: 'Protocol version', value: String(PROTOCOL_VERSION) },
          { label: 'Host', value: this.host },
          { label: 'Video', value: 'H.264' },
          { label: 'Pictures per second', value: String(pictures), hint: 'Only changes are sent: 0 when nothing moves' },
          { label: 'Data received', value: `${((bytes * 8) / 1e6).toFixed(1)} Mbit/s` },
          {
            label: 'Decode and draw',
            value: delay === undefined ? '–' : `${delay.toFixed(1)} ms`,
            hint: "From receiving a picture to having drawn it; the network isn't included",
          },
        ])
        break
      }
      case 'cursor':
        if (this.canvas) this.canvas.style.cursor = cursorStyle(m.image)
        break
      case 'sound':
        if (this.audio.muted) break
        this.player ??= new Player(this.audio.volume, (status) => this.setAudioStatus(status))
        this.player.play(m.piece)
        break
      case 'clipboard':
        if (!this.capabilities.clipboardSync || !this.clipboardSharing) break
        this.clipboardText = m.text
        this.events.emit('clipboard', m.text)
        // Only while the page has the focus; the sidebar has a button for later.
        if (document.hasFocus()) navigator.clipboard?.writeText(m.text).catch(() => {})
        break
      case 'closed':
        this.end(m.code, m.reason, m.lost)
        break
    }
  }

  /** The connection is over. What it showed last stays on screen. */
  private end(code: number | undefined, reason: string, lost: boolean): void {
    const wasConnected = this.connected
    const retry = lost && wasConnected
    this.stop()
    switch (code) {
      case Close.done:
        this.setStatus('disconnected')
        break
      case Close.replaced:
        // Coming back by itself would throw the other one out in turn.
        this.setStatus('disconnected', 'Another Slipstream viewer took over this screen. Reconnect to take it back.')
        break
      case Close.stopped:
        // After a revert the machine is there again at once.
        this.setStatus('disconnected', reason, retry)
        break
      case undefined:
        this.setStatus('error', wasConnected ? 'Connection lost' : "Couldn't connect", retry)
        break
      case Close.error:
        this.setStatus('error', reason || 'Connection lost', retry)
        break
      default:
        this.setStatus('error', reason || 'Connection lost')
    }
  }

  private stop(): void {
    this.connected = false
    this.stopInput.abort()
    this.player?.close()
    this.player = undefined
    if (this.canvas) this.canvas.style.cursor = ''
    this.resizer.stop()
    this.resizeObserver?.disconnect()
    // It closes the connection cleanly, and there is nothing left to wait for.
    this.worker?.postMessage({ type: 'stop' } satisfies ToWorker)
    const worker = this.worker
    if (worker) setTimeout(() => worker.terminate(), 1000)
    this.worker = undefined
  }

  private setStatus(status: ConsoleStatus, message?: string, retry?: boolean): void {
    this.events.emit('status', { status, message, retry })
  }

  private requestGuestSize(delay?: number): void {
    if (!this.layout || !this.connected || this.scaleMode !== 'remote') return
    this.resizer.request(this.layout.viewportSize(), delay)
  }

  private send(message: ClientMessage): void {
    if (this.connected) this.worker?.postMessage({ type: 'send', message } satisfies ToWorker)
  }

  private sendKey = (code: string, pressed: boolean): boolean => {
    const key = linuxKey(code)
    if (key !== undefined) this.send({ type: 'key', code: key, pressed })
    return this.connected
  }

  private listen(canvas: HTMLCanvasElement): void {
    const { signal } = this.stopInput
    const on = <K extends keyof HTMLElementEventMap>(type: K, handler: (e: HTMLElementEventMap[K]) => void) =>
      canvas.addEventListener(type, handler, { signal, passive: false })

    const move = (e: PointerEvent) => {
      const r = canvas.getBoundingClientRect()
      if (!r.width || !r.height) return
      const place = (at: number, size: number) => Math.round(Math.min(1, Math.max(0, at / size)) * 65535)
      this.send({ type: 'mouseMove', x: place(e.clientX - r.left, r.width), y: place(e.clientY - r.top, r.height) })
    }
    // Pointer events only say when the first button goes down and the last
    // one goes up; mouse events tell of each.
    on('pointermove', move)
    // As the other consoles do.
    on('pointerenter', () => this.focus())
    on('pointerdown', (e) => {
      canvas.setPointerCapture(e.pointerId)
      move(e)
    })
    const button = (e: MouseEvent, pressed: boolean) => {
      e.preventDefault()
      const b = BUTTONS[e.button]
      if (b) this.send({ type: 'mouseButton', button: b, pressed })
    }
    on('mousedown', (e) => {
      this.focus()
      button(e, true)
    })
    on('mouseup', (e) => button(e, false))
    on('contextmenu', (e) => e.preventDefault())
    // Firefox goes back and forward on these otherwise.
    on('auxclick', (e) => e.preventDefault())
    on('wheel', (e) => {
      e.preventDefault()
      const unit = NOTCH / (e.deltaMode === WheelEvent.DOM_DELTA_PIXEL ? NOTCH_PIXELS : NOTCH_LINES)
      this.wheel.x += e.deltaX * unit
      this.wheel.y += e.deltaY * unit
      const [dx, dy] = [Math.trunc(this.wheel.x), Math.trunc(this.wheel.y)]
      this.wheel.x -= dx
      this.wheel.y -= dy
      if (dx || dy) this.send({ type: 'wheel', dx, dy })
    })

    const releaseAll = () => this.send({ type: 'releaseAll' })
    on('keydown', (e) => {
      if (linuxKey(e.code) === undefined) return
      e.preventDefault()
      // The guest repeats keys that are held by itself.
      if (!e.repeat) this.sendKey(e.code, true)
    })
    on('keyup', (e) => {
      if (linuxKey(e.code) === undefined) return
      e.preventDefault()
      this.sendKey(e.code, false)
      // macOS doesn't tell of keys let go while Command is held.
      if (e.code.startsWith('Meta')) releaseAll()
    })
    on('blur', releaseAll)
    window.addEventListener('blur', releaseAll, { signal })
  }
}

/** How often this screen shows a new picture; undefined if the page isn't visible. */
function refreshRate(): Promise<number | undefined> {
  const FRAMES = 20
  return new Promise((resolve) => {
    if (document.visibilityState !== 'visible') return resolve(undefined)
    const times: number[] = []
    const frame = (now: number) => {
      times.push(now)
      if (times.length <= FRAMES) {
        requestAnimationFrame(frame)
        return
      }
      // Frames that the page missed are longer; the middle one isn't.
      const gaps = times.slice(1).map((t, i) => t - times[i]!).sort((a, b) => a - b)
      const usual = gaps.filter((g) => g < gaps[FRAMES >> 1]! * 1.5)
      resolve(Math.round((1000 * usual.length) / usual.reduce((a, b) => a + b, 0)))
    }
    requestAnimationFrame(frame)
  })
}

/** Why this browser can't show Slipstream consoles, if it can't. */
function unsupported(): string | undefined {
  if (!window.isSecureContext) {
    return 'Slipstream needs a secure page: open Quicksand over HTTPS (or on localhost), or use SPICE or VNC.'
  }
  if (typeof VideoDecoder === 'undefined') {
    return "This browser can't decode Slipstream's video. Update it, or use SPICE or VNC."
  }
  return undefined
}
