import Guacamole from "guacamole-common-js";

type ClipboardData = {
  data: string | Blob;
  type: string;
}

class Clipboard {
  client: Guacamole.Client;
  cache: ClipboardData | undefined = undefined;
  enabled: boolean;

  constructor(client: Guacamole.Client) {
    this.client = client;
    this.enabled = true;
  }

  install() {
    this.client.onclipboard = this.onClipboard;
    this.getLocalClipboard().then((data) => (this.cache = data));

    window.addEventListener("load", this.update, true);
    window.addEventListener("copy", this.update);
    window.addEventListener("cut", this.update);
    window.addEventListener("focus", this.onFocus, true);
  }

  uninstall() {
    this.client.onclipboard = null;
    window.removeEventListener("load", this.update, true);
    window.removeEventListener("copy", this.update);
    window.removeEventListener("cut", this.update);
    window.removeEventListener("focus", this.onFocus, true);
  }

  /**
   * Sync the remote clipboard with the browser's clipboard when the window
   * itself regains focus. Stored as a stable reference so it can be removed
   * again in {@link uninstall}.
   */
  onFocus = (e: FocusEvent) => {
    if (e.target === window) {
      this.update();
    }
  };

  /**
   * Set the remote clipboard to the contents of the browser's clipboard
   */
  update = () => {
    this.getLocalClipboard().then((data) => {
      this.cache = data;
      this.setRemoteClipboard();
    });
  };

  /**
   * Set the remote clipboard to the contents of the cache
   */
  setRemoteClipboard() {
    if (!this.cache) {
      return;
    }

    const stream = this.client.createClipboardStream(this.cache.type);

    if (typeof this.cache.data === "string") {
      const writer = new Guacamole.StringWriter(stream);
      writer.sendText(this.cache.data);
      writer.sendEnd();
    } else {
      const writer = new Guacamole.BlobWriter(stream);
      writer.oncomplete = function clipboardSent() {
        writer.sendEnd();
      };
      writer.sendBlob(this.cache.data);
    }
  }

  /**
   * Whether the browser will let us read the clipboard automatically (i.e. not
   * in response to an explicit user paste) without showing a prompt.
   *
   * This is gated behind the `clipboard-read` permission, which only Chromium
   * implements. Firefox doesn't support the query (it throws) and would instead
   * pop up a native "Paste" context menu on every focus/copy event, so we treat
   * an unsupported query as "not allowed" and skip the automatic read entirely.
   */
  async canAutoReadClipboard(): Promise<boolean> {
    if (!navigator.clipboard?.readText) return false;
    if (!navigator.permissions?.query) return false;

    try {
      const status = await navigator.permissions.query({ name: "clipboard-read" as PermissionName });
      return status.state === "granted" || status.state === "prompt";
    } catch (_) {
      return false;
    }
  }

  /**
   * Get the text from the browser's clipboard
   * @returns Promise<ClipboardData | undefined>
   */
  async getLocalClipboard(): Promise<ClipboardData | undefined> {
    if (!(await this.canAutoReadClipboard())) return undefined;

    try {
      const text = await navigator.clipboard.readText();
      return {
        type: "text/plain",
        data: text
      };
    } catch (_) {
      return undefined;
    }
  }

  /**
   * Set the data in the browser's clipboard
   */
  async setLocalClipboard(data: ClipboardData) {
    if (data.type === "text/plain" && typeof data.data === "string") {
      if (navigator.clipboard && navigator.clipboard.writeText) {
        await navigator.clipboard.writeText(data.data);
      }
    }

  }

  /**
   * Handle received clipboard data and set the local clipboard
   */
  onClipboard = (stream: Guacamole.InputStream, mimetype: string) => {
    if (/^text\//.exec(mimetype)) {
      const reader = new Guacamole.StringReader(stream);

      // Assemble received data into a single string
      let data = "";
      reader.ontext = (text) => {
        data += text;
      };

      // Set clipboard contents once stream is finished
      reader.onend = () => {
        this.cache = {
          type: mimetype,
          data: data
        };
        if (this.enabled) {
          this.setLocalClipboard(this.cache);
        }
      };
    } else {
      const reader = new Guacamole.BlobReader(stream, mimetype);
      reader.onend = () => {
        this.cache = {
          type: mimetype,
          data: reader.getBlob()
        };
        if (this.enabled) {
          this.setLocalClipboard(this.cache);
        }
      };
    }
  };
}

export default Clipboard;
