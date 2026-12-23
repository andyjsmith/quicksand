import type { Pixels } from './exact.ts'
import type { Rect } from './protocol.ts'

/** What to change on the canvas for one picture. */
export interface Paint {
  seq: number
  width: number
  height: number
  /** The whole picture as the video has it, of which only `changed` counts. */
  frame?: VideoFrame
  changed: Rect[]
  /** Exact pixels, which go on top. */
  pixels: Pixels[]
}

/**
 * Draws pictures on a canvas of the page.
 *
 * The worker could draw on it by itself (transferControlToOffscreen), but then
 * Firefox 162 sometimes froze for ten seconds when a screenshot was taken
 * while the page was reading the canvas as well, as previews do.
 */
export class Painter {
  private canvas: HTMLCanvasElement
  private context: CanvasRenderingContext2D

  constructor(canvas: HTMLCanvasElement) {
    this.canvas = canvas
    const context = canvas.getContext('2d', { alpha: false })
    if (!context) throw new Error("This browser can't draw on a canvas")
    this.context = context
  }

  /** Draws a picture. Returns whether it has another size than the last. */
  paint({ width, height, frame, changed, pixels }: Paint): boolean {
    const resized = this.canvas.width !== width || this.canvas.height !== height
    if (resized) {
      this.canvas.width = width
      this.canvas.height = height
    }
    if (frame) {
      this.paintVideo(frame, changed, width * height)
      frame.close()
    }
    for (const { rgba, w, h, x, y } of pixels) this.context.putImageData(new ImageData(rgba, w, h), x, y)
    return resized
  }

  private paintVideo(frame: VideoFrame, changed: Rect[], area: number): void {
    const c = this.context
    if (changed.length === 1 && changed[0]!.w * changed[0]!.h === area) {
      c.drawImage(frame, 0, 0)
      return
    }
    // Everything else has to stay: it may show exact pixels already.
    c.save()
    c.beginPath()
    for (const { x, y, w, h } of changed) c.rect(x, y, w, h)
    c.clip()
    c.drawImage(frame, 0, 0)
    c.restore()
  }
}
