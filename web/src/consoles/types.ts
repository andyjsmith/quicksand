// The common console interface. Every display method (SPICE, VNC, and later
// text consoles) implements ConsoleDriver; the console view and sidebar only
// talk to this interface and adapt to the advertised capabilities.

/** Best first, as the server lists what a VM supports. */
export const consoleProtocols = ['slipstream', 'spice', 'vnc'] as const
export type ConsoleProtocol = (typeof consoleProtocols)[number]

export const isConsoleProtocol = (p: unknown): p is ConsoleProtocol =>
  (consoleProtocols as readonly unknown[]).includes(p)

export type ConsoleStatus = 'idle' | 'connecting' | 'connected' | 'disconnected' | 'error'

/**
 * How the guest display is fitted into the viewport.
 * - remote: ask the guest to change its resolution to match the viewport
 * - fit: scale the guest display to fit the viewport
 * - none: show the display at its native size, scrolling if needed
 */
export type ScaleMode = 'remote' | 'fit' | 'none'

export interface ConsoleCapabilities {
  /** Scale modes usable right now, in order of preference. */
  scaleModes: ScaleMode[]
  /** The guest clipboard follows the local clipboard automatically. */
  clipboardSync: boolean
  /** Text can be placed on the guest clipboard explicitly. */
  clipboardSend: boolean
  /** Guest audio can be played. */
  audio: boolean
  /** Key combinations can be sent. */
  keyCombos: boolean
  /** Text can be typed into the guest as keystrokes. */
  typeText: boolean
}

/** A console session as issued by the server. */
export interface ConsoleSession {
  id: string
  protocol: ConsoleProtocol
  password: string
  title: string
  /** Websocket path on the Quicksand server. */
  path: string
  /** Slipstream: the clipboard can be shared over the connection. */
  clipboard?: boolean
}

export interface DisplaySize {
  width: number
  height: number
}

/**
 * Guest audio playback.
 * - idle: the guest is not sending audio
 * - playing: audio is reaching the speakers
 * - blocked: the browser refused to start playback until the user interacts
 * - error: playback failed
 */
export type AudioStatus = 'idle' | 'playing' | 'blocked' | 'error'

/** Something to know about a connection, for finding problems. */
export interface ConsoleDetail {
  label: string
  value: string
  hint?: string
}

export interface ConsoleEvents {
  /** `retry` says that the connection was lost and connecting again may work. */
  status: { status: ConsoleStatus; message?: string; retry?: boolean }
  capabilities: ConsoleCapabilities
  /** Text the guest placed on its clipboard. */
  clipboard: string
  /** The guest display resolution changed. */
  resolution: DisplaySize
  audio: { status: AudioStatus; message?: string }
  /** The protocol's own details, each time all of them. */
  details: ConsoleDetail[]
}

export interface AudioSettings {
  muted: boolean
  /** 0..1 */
  volume: number
}

/** How the guest's screen is sent, for protocols that can be told. */
export interface VideoSettings {
  /** Highest frame rate; 0 follows this computer's screen. */
  fps: number
  /** Sharpness of moving pictures, 1 to 100. */
  quality: number
  /** Megabits per second; 0 follows the network. */
  bitrateMbps: number
  /** Send areas that stopped changing again, without any loss. */
  exact: boolean
}

export const defaultVideoSettings: Readonly<VideoSettings> = { fps: 0, quality: 75, bitrateMbps: 0, exact: true }

export interface ConnectOptions {
  scaleMode: ScaleMode
  audio: AudioSettings
  video: VideoSettings
  /**
   * Changes the guest resolution another way (through the Quicksand agent),
   * for the remote scale mode when the protocol can't.
   */
  resizeGuest?: (size: DisplaySize) => Promise<unknown>
  /**
   * Use resizeGuest even when the protocol could resize the guest itself
   * (Windows' SPICE agent only manages custom sizes with QXL displays).
   */
  preferResizeGuest?: boolean
}

export interface ConsoleDriver {
  readonly protocol: ConsoleProtocol
  readonly capabilities: ConsoleCapabilities

  on<K extends keyof ConsoleEvents>(event: K, handler: (payload: ConsoleEvents[K]) => void): () => void

  /** Attach to a container element and start connecting. */
  connect(container: HTMLElement, session: ConsoleSession, options: ConnectOptions): void
  /** Close the connection and remove everything added to the container. */
  disconnect(): void
  /** Give keyboard focus to the console. */
  focus(): void

  /** Press keys in order, then release them in reverse (KeyboardEvent.code names). */
  sendKeys(codes: string[]): Promise<void>
  /** Type text as keystrokes. Resolves with characters that could not be typed. */
  typeText(text: string): Promise<{ skipped: string[] }>
  /** Put text on the guest clipboard. */
  sendClipboard(text: string): Promise<void>
  /**
   * Starts resizing the guest through the Quicksand agent (see
   * ConnectOptions.resizeGuest), for an agent that came up after connecting.
   */
  setGuestResize(resize: (size: DisplaySize) => Promise<unknown>, prefer: boolean): void
  /**
   * Turns automatic clipboard sharing on or off: guest copies reaching the
   * local clipboard, and Ctrl+V pasting it into the guest. Off, the guest
   * clipboard only changes through sendClipboard.
   */
  setClipboardSharing(on: boolean): void
  setScaleMode(mode: ScaleMode): void
  setAudio(settings: AudioSettings): void
  /** Only for protocols that can be told how to send the screen. */
  setVideo?(settings: VideoSettings): void
  /** Retry audio playback the browser blocked. Call from a user gesture. */
  resumeAudio(): void
  /** The canvas showing the guest display, for preview screenshots. */
  snapshot(): HTMLCanvasElement | null
}
