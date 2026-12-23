# Slipstream in the browser

A client for [Slipstream](https://github.com/andyjsmith/slipstream)'s protocol. It doesn't depend on Vue or on the
rest of Quicksand, so it can move elsewhere.

| File | |
| --- | --- |
| `wire.ts` | Reads and writes [postcard](https://postcard.jamesmunns.com/wire-format)'s format |
| `protocol.ts` | The messages, and the version |
| `keys.ts` | `KeyboardEvent.code` to Linux key codes |
| `exact.ts` | Unpacks exact pixels |
| `order.ts` | Puts pictures back in order |
| `screen.ts` | Decodes pictures |
| `painter.ts` | Draws them on a canvas |
| `cursor.ts` | Makes a CSS cursor of the desktop's |
| `sound.ts`, `player.ts` | Put packets of sound together, and play them |
| `link.ts` | The websocket. Browsers have no plain QUIC, so a server has to carry the streams: see `internal/slipstream/bridge.go` |
| `worker.ts` | Runs all but `painter.ts`, `cursor.ts` and `player.ts` in a worker, off the page's own thread |

`npm test` checks the format against messages encoded by Slipstream itself.
