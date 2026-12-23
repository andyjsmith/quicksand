// Slipstream's messages. slip-proto in the Slipstream repository defines them;
// variants are numbered in the order they are declared there.

import { Reader, Writer } from './wire.ts'

/**
 * The protocol version spoken here. The server has its own (ProtocolVersion in
 * internal/slipstream/wire.go) and both must be the same: change them together.
 */
export const PROTOCOL_VERSION = 5

/** Why a host closes the connection. */
export const Close = { done: 0, refused: 1, replaced: 2, error: 3, stopped: 4, notAllowed: 5, version: 6 } as const

export interface Settings {
  /** Highest frame rate; 0 means as fast as the host allows. */
  fps: number
  /** Sharpness of moving pictures, 1 to 100. */
  quality: number
  /** Megabits per second; 0 lets the host decide. */
  bitrateMbps: number
  /** Resend areas that stopped changing as exact pixels. */
  exact: boolean
  audio: boolean
}

export type MouseButton = 'left' | 'right' | 'middle' | 'back' | 'forward'
const BUTTONS: MouseButton[] = ['left', 'right', 'middle', 'back', 'forward']

export type ClientMessage =
  /** Position across the screen, 0 to 65535 on each axis. */
  | { type: 'mouseMove'; x: number; y: number }
  | { type: 'mouseButton'; button: MouseButton; pressed: boolean }
  /** 120 units per notch. Positive is right and down. */
  | { type: 'wheel'; dx: number; dy: number }
  /** A Linux key code. */
  | { type: 'key'; code: number; pressed: boolean }
  | { type: 'releaseAll' }
  | { type: 'ack'; seq: number }
  | { type: 'requestKeyframe' }
  | { type: 'settings'; settings: Settings }
  /** The size the screen should have. The pictures say what came of it. */
  | { type: 'resize'; width: number; height: number }
  /** Text the user copied. */
  | { type: 'clipboard'; text: string }

/** Hosts don't take more text than this for the clipboard, in bytes. */
export const MAX_CLIPBOARD = 1 << 20

/** Virtual machines have only one screen. */
const SCREEN = 0

/** Encodes a message with its length in front, after `prefix`. */
export function encode(m: ClientMessage, prefix: number[] = []): Uint8Array<ArrayBuffer> {
  const w = new Writer()
  switch (m.type) {
    case 'mouseMove':
      w.uint(0).u8(SCREEN).uint(m.x).uint(m.y)
      break
    case 'mouseButton':
      w.uint(1).uint(BUTTONS.indexOf(m.button)).bool(m.pressed)
      break
    case 'wheel':
      w.uint(2).int(m.dx).int(m.dy)
      break
    case 'key':
      w.uint(3).uint(m.code).bool(m.pressed)
      break
    case 'releaseAll':
      w.uint(4)
      break
    case 'ack':
      w.uint(5).u8(SCREEN).uint(m.seq)
      break
    case 'requestKeyframe':
      w.uint(6).u8(SCREEN)
      break
    case 'resize':
      // A list of one screen at 0, 0. A scale of 0 leaves that to the desktop.
      w.uint(8).uint(1).int(0).int(0).uint(m.width).uint(m.height).uint(0)
      break
    case 'clipboard':
      w.uint(9).text(m.text)
      break
    case 'settings': {
      const s = m.settings
      w.uint(7).uint(s.fps).u8(s.quality).uint(s.bitrateMbps).bool(s.exact).bool(s.audio)
      break
    }
  }
  return w.finish(prefix)
}

export interface CursorImage {
  width: number
  height: number
  hotX: number
  hotY: number
  /** Premultiplied BGRA. */
  bgra: Uint8Array
}

export type ServerMessage =
  | { type: 'welcome'; maxFps: number; host: string; desktop: string }
  /** null hides the cursor. */
  | { type: 'cursor'; image: CursorImage | null }
  | { type: 'clipboard'; text: string }
  /** One that only matters while logging in, which the server does. */
  | { type: 'other' }

/** Decodes a message, given without its length. */
export function decode(bytes: Uint8Array): ServerMessage {
  const r = new Reader(bytes)
  switch (r.uint()) {
    case 0: {
      const maxFps = r.uint()
      r.uint() // the codec: there is only H.264
      r.uint() // how many screens it can have
      return { type: 'welcome', maxFps, host: r.text(), desktop: r.text() }
    }
    case 4: {
      if (!r.bool()) return { type: 'cursor', image: null }
      const [width, height, hotX, hotY] = [r.uint(), r.uint(), r.uint(), r.uint()]
      return { type: 'cursor', image: { width, height, hotX, hotY, bgra: r.blob() } }
    }
    case 5:
      return { type: 'clipboard', text: r.text() }
    default:
      return { type: 'other' }
  }
}

export interface Rect {
  x: number
  y: number
  w: number
  h: number
}

export interface Picture {
  seq: number
  keyframe: boolean
  width: number
  height: number
  /** H.264 as an Annex B byte stream; empty if there are only exact pixels. */
  video: Uint8Array
  /** What the video changed. The rest may show exact pixels, and must stay. */
  changed: Rect[]
  /** Areas with exact pixels, which `exact` holds compressed. */
  tiles: Rect[]
  exact: Uint8Array
}

const MAX_SIZE = 8192

/** Decodes a picture's whole stream. */
export function decodePicture(stream: Uint8Array): Picture {
  if (stream.length < 4) throw new Error('Picture is cut short')
  const head = new DataView(stream.buffer, stream.byteOffset).getUint32(0, true)
  const all = new Reader(stream.subarray(4))
  const r = new Reader(all.take(head))
  r.u8() // the screen
  const seq = r.uint()
  const keyframe = r.bool()
  r.uint() // how long the host took
  const [width, height, videoLength] = [r.uint(), r.uint(), r.uint()]
  if (width < 16 || height < 16 || width > MAX_SIZE || height > MAX_SIZE) {
    throw new Error(`Unusable picture size ${width}×${height}`)
  }
  const changed = unpackBlocks(r.blob(), width, height)
  const tiles = Array.from({ length: r.uint() }, () => {
    const t = { x: r.uint(), y: r.uint(), w: r.uint(), h: r.uint() }
    if (!t.w || !t.h || t.x + t.w > width || t.y + t.h > height) throw new Error('Exact pixels outside the picture')
    return t
  })
  return {
    seq, keyframe, width, height,
    video: all.take(videoLength),
    changed: joinRows(changed),
    tiles,
    exact: stream.subarray(4 + head + videoLength),
  }
}

const BLOCK = 16

/**
 * Unpacks which 16×16 blocks changed: lengths of runs, alternating between
 * unchanged and changed. Returns strips one block high.
 */
export function unpackBlocks(packed: Uint8Array, width: number, height: number): Rect[] {
  const across = Math.ceil(width / BLOCK)
  const total = across * Math.ceil(height / BLOCK)
  const out: Rect[] = []
  let at = 0
  let changed = false
  for (let i = 0; i < packed.length; ) {
    let run = 0
    for (let scale = 1; ; scale *= 128) {
      const b = packed[i++]
      if (b === undefined || scale > 2 ** 28) throw new Error('Damaged block list')
      run += (b & 0x7f) * scale
      if (b < 0x80) break
    }
    const end = at + run
    if (end > total) throw new Error('Block list is longer than the picture')
    while (changed && at < end) {
      const column = at % across
      const length = Math.min(end - at, across - column)
      const [x, y] = [column * BLOCK, Math.floor(at / across) * BLOCK]
      out.push({ x, y, w: Math.min(length * BLOCK, width - x), h: Math.min(BLOCK, height - y) })
      at += length
    }
    at = end
    changed = !changed
  }
  return out
}

/** Joins strips that sit exactly below each other, so there is less to draw. */
export function joinRows(strips: Rect[]): Rect[] {
  const out: Rect[] = []
  const open = new Map<string, Rect>()
  for (const s of strips) {
    const key = `${s.x},${s.w}`
    const above = open.get(key)
    if (above && above.y + above.h === s.y) {
      above.h += s.h
      continue
    }
    const r = { ...s }
    out.push(r)
    open.set(key, r)
  }
  return out
}
