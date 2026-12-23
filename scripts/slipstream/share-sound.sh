#!/bin/sh
# Makes a Linux guest play its sound to all its sound cards at once, so that
# both SPICE and Slipstream consoles can hear it. Each of them has its own card,
# and a desktop plays to one card only. Needs PipeWire (the default on current
# Ubuntu, Debian and Fedora desktops). See docs/slipstream.md.
#
# Usage, as root in the guest:
#   sh share-sound.sh
# Undo it by deleting /etc/pipewire/pipewire.conf.d/50-console-sound.conf.
# Either takes effect at the next sign-in or restart.
set -eu

[ "$(id -u)" = 0 ] || { echo "Run this as root." >&2; exit 1; }
command -v pipewire >/dev/null || { echo "This guest doesn't use PipeWire." >&2; exit 1; }

mkdir -p /etc/pipewire/pipewire.conf.d
cat > /etc/pipewire/pipewire.conf.d/50-console-sound.conf <<'C'
# Plays sound to every sound card: SPICE and Slipstream consoles each have
# their own, and only hear what is played there.
context.modules = [
  { name = libpipewire-module-combine-stream
    args = {
      combine.mode = sink
      node.name = "console_sound"
      node.description = "Console sound"
      combine.latency-compensate = false
      combine.props = {
        audio.position = [ FL FR ]
        # Above the cards themselves, so that this is the default.
        priority.session = 2000
        priority.driver = 2000
      }
      stream.rules = [
        { matches = [ { media.class = "Audio/Sink" node.name = "~alsa_output.*" } ]
          actions = { create-stream = { } } }
      ]
    }
  }
]
C
echo "Done. Restart the VM, or sign out and in again."
