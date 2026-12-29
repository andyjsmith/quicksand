import { Emitter } from '../emitter'
import { sendKeyCombo, typeWithKeys } from '../keyboard'
import { DisplayLayout, websocketURL } from '../layout'
import type {
  AudioSettings,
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
import { watchClipboardRead } from '../clipboard'
import { GuestResizer } from '../guestResize'
import { interceptPaste } from '../paste'
import { Close, PROTOCOL_VERSION, unsupported, Viewer, type Stats } from 'slipstream-web'

// Lets the text reach the guest before the V keystroke makes it paste.
const PASTE_KEY_DELAY_MS = 50
// An image takes longer. After this, the V keystroke follows regardless.
const PASTE_IMAGE_MS = 10_000

/**
 * A Slipstream console: H.264 video decoded by the browser, with exact pixels
 * for what stands still. The client itself comes with Slipstream.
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
  private viewer?: Viewer
  private layout?: DisplayLayout
  private connected = false
  /** The computer at the other end. */
  private host = ''
  private scaleMode: ScaleMode = 'fit'
  private resizer: GuestResizer
  private resizeObserver?: ResizeObserver
  private stopSharing = new AbortController()
  private clipboardSharing = true
  /** The browser lets us read the clipboard without asking (Chromium, once granted). */
  private canReadClipboard = false
  /** The text both sides have, which needn't be sent again. */
  private clipboardText = ''
  private takesImages = false
  /** Images on their way to the guest, and what to do once they are there. */
  private sending = new Map<number, () => void>()

  constructor() {
    this.resizer = this.ownResizer()
  }

  on<K extends keyof ConsoleEvents>(event: K, handler: (payload: ConsoleEvents[K]) => void) {
    return this.events.on(event, handler)
  }

  connect(container: HTMLElement, session: ConsoleSession, options: ConnectOptions): void {
    this.scaleMode = options.scaleMode
    this.setStatus('connecting')
    const missing = unsupported()
    if (missing) {
      this.setStatus('error', MISSING[missing])
      return
    }

    const viewer = new Viewer(
      // Pasting is up to us, as the user can turn clipboard sharing off.
      { url: websocketURL(session.path), video: options.video, audio: options.audio, paste: false },
      {
        connected: ({ host }) => {
          this.connected = true
          this.host = host
          this.setStatus('connected')
          this.requestGuestSize(0)
        },
        resized: (size) => this.layout?.setDisplaySize(size),
        closed: ({ code, reason, lost }) => this.end(code, reason, lost),
        clipboard: (text) => this.receiveClipboard(text),
        clipboardImage: (png) => this.receiveImage(png),
        accepts: ({ images }) => (this.takesImages = images),
        transferEnded: ({ id }) => {
          this.sending.get(id)?.()
          this.sending.delete(id)
        },
        audio: (status) => this.events.emit('audio', { status }),
        stats: (stats) => this.showStats(stats),
      },
    )
    this.viewer = viewer
    const { canvas } = viewer
    canvas.style.display = 'block'
    // As the other consoles do.
    canvas.addEventListener('pointerenter', () => this.focus())
    this.layout = new DisplayLayout(container, canvas, (size) => this.events.emit('resolution', size))
    this.layout.setMode(this.scaleMode)
    this.resizeObserver = new ResizeObserver(() => this.requestGuestSize())
    this.resizeObserver.observe(container)
    if (session.clipboard) this.shareClipboard(container)
    if (options.resizeGuest) this.setGuestResize(options.resizeGuest, options.preferResizeGuest ?? false)
  }

  disconnect(): void {
    this.stop()
    this.layout?.destroy()
    this.layout = undefined
    this.viewer = undefined
    this.setStatus('disconnected')
    this.events.clear()
  }

  focus(): void {
    this.viewer?.focus()
  }

  snapshot(): HTMLCanvasElement | null {
    return this.connected ? (this.viewer?.canvas ?? null) : null
  }

  sendKeys(codes: string[]): Promise<void> {
    return sendKeyCombo(this.sendKey, codes)
  }

  typeText(text: string): Promise<{ skipped: string[] }> {
    return typeWithKeys(this.sendKey, text)
  }

  async sendClipboard(text: string): Promise<void> {
    this.viewer?.sendClipboard(text)
    this.clipboardText = text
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
      async ({ width, height }) => this.viewer?.resize(width, height),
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
    this.viewer?.setAudio(settings)
  }

  setVideo(settings: VideoSettings): void {
    this.viewer?.setVideo(settings)
  }

  resumeAudio(): void {
    this.viewer?.resumeAudio()
  }

  /** Shares the clipboard over the connection. The guest needs spice-vdagent for it. */
  private shareClipboard(container: HTMLElement): void {
    this.capabilities = { ...this.capabilities, clipboardSync: true, clipboardSend: true }
    this.events.emit('capabilities', this.capabilities)
    const { signal } = this.stopSharing
    signal.addEventListener('abort', watchClipboardRead((state) => (this.canReadClipboard = state === 'granted')))
    const stop = interceptPaste(container, {
      active: () => this.connected && this.clipboardSharing,
      deliver: async (text) => {
        await this.sendClipboard(text)
        await new Promise((resolve) => setTimeout(resolve, PASTE_KEY_DELAY_MS))
      },
      deliverImage: (png) => this.sendImage(png),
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

  /** Puts a PNG image on the guest clipboard. Resolves once it is there, or can't get there. */
  private async sendImage(png: Blob): Promise<void> {
    if (!this.viewer || !this.takesImages) return
    const id = this.viewer.sendImage(png)
    await new Promise<void>((resolve) => {
      this.sending.set(id, resolve)
      setTimeout(resolve, PASTE_IMAGE_MS)
    })
  }

  private receiveImage(png: Blob): void {
    if (!this.capabilities.clipboardSync || !this.clipboardSharing) return
    this.clipboardText = ''
    if (document.hasFocus()) navigator.clipboard?.write([new ClipboardItem({ 'image/png': png })]).catch(() => {})
  }

  private showStats({ pictures, bytes, delay }: Stats): void {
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
  }

  private receiveClipboard(text: string): void {
    if (!this.capabilities.clipboardSync || !this.clipboardSharing) return
    this.clipboardText = text
    this.events.emit('clipboard', text)
    // Only while the page has the focus; the sidebar has a button for later.
    if (document.hasFocus()) navigator.clipboard?.writeText(text).catch(() => {})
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
    this.stopSharing.abort()
    this.resizer.stop()
    this.resizeObserver?.disconnect()
    this.viewer?.close()
  }

  private setStatus(status: ConsoleStatus, message?: string, retry?: boolean): void {
    this.events.emit('status', { status, message, retry })
  }

  private requestGuestSize(delay?: number): void {
    if (!this.layout || !this.connected || this.scaleMode !== 'remote') return
    this.resizer.request(this.layout.viewportSize(), delay)
  }

  private sendKey = (code: string, pressed: boolean): boolean => {
    this.viewer?.sendKey(code, pressed)
    return this.connected
  }
}

/** What to tell when this browser can't show Slipstream consoles. */
const MISSING = {
  insecure: 'Slipstream needs a secure page: open Quicksand over HTTPS (or on localhost), or use SPICE or VNC.',
  'no-decoder': "This browser can't decode Slipstream's video. Update it, or use SPICE or VNC.",
}
