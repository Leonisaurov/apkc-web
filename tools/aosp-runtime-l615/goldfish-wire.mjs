// SPDX-License-Identifier: Apache-2.0
// Narrow host-side Goldfish command decoder, for APKC diagnostic integration.
// Opcode values are from the captured upstream Oreo generated encoders.
// Protocol v1 checksum is reverseBits32(packet length without trailer) and
// sequence number (NOT a content integrity checksum). See AOSP
// shared/OpenglCodecCommon/ChecksumCalculator.cpp, commit e877c8a2...
// This intentionally implements only the listed commands. Unsupported commands
// fail closed. It is not a full Goldfish host renderer or a guest pipe device.
const commands = new Map([
  [0x401, ["clearColor", 16, "f"]],
  [0x42d, ["clear", 4, "u"]],
  [0x48e, ["viewport", 16, "i"]],
  [0x810, ["clearColor", 16, "f"]],
  [0x80f, ["clear", 4, "u"]],
  [0x88d, ["viewport", 16, "i"]],
  [0x83c, ["getError", 0, "q"]], // verified OP_glGetError, upstream generated gl2_enc.cpp
  [10008, ["rcCreateContext",12,"rcu"]],
  [10009, ["rcDestroyContext",4,"u"]],
  [10010, ["rcCreateWindowSurface",12,"rcu"]],
  [10011, ["rcDestroyWindowSurface",4,"u"]],
  [10012, ["rcCreateColorBuffer",12,"rcu"]],
  [10013, ["rcOpenColorBuffer",4,"u"]],
  [10014, ["rcCloseColorBuffer",4,"u"]],
  [10015, ["rcSetWindowColorBuffer",8,"u"]],
  [10016, ["rcFlushWindowColorBuffer",4,"rcu"]],
  [10017, ["rcMakeCurrent",12,"rcu"]],
  [10018, ["rcFBPost",4,"u"]],
  [10003, ["rcGetGLString", 12, "rcstr"]],
  [10028, ["rcSelectChecksumHelper", 8, "rcselect"]],
]);
export function reverseBits32(x) {
  x >>>= 0;
  x = ((x >>> 16) | (x << 16)) >>> 0;
  x = (((x & 0xff00ff00) >>> 8) | ((x & 0x00ff00ff) << 8)) >>> 0;
  x = (((x & 0xf0f0f0f0) >>> 4) | ((x & 0x0f0f0f0f) << 4)) >>> 0;
  x = (((x & 0xcccccccc) >>> 2) | ((x & 0x33333333) << 2)) >>> 0;
  return (((x & 0xaaaaaaaa) >>> 1) | ((x & 0x55555555) << 1)) >>> 0;
}
export class GoldfishWireDecoder {
  #buffer = new Uint8Array(32);
  #used = 0;
  #size = 0;
  #sequence = 0;
  #replySequence = 0;
  #wireSequence = 0;
  #selected = false;
  #advertised = false;
  #reply;
  #failed = false;
  #finished = false;
  #sink;
  #version;
  #profile;
  constructor({version = 0, profile, sink, reply} = {}) {
    if (![0, 1].includes(version)) throw new Error("unsupported checksum version");
    if (!["gles1", "gles2", "renderControl", "opengles"].includes(profile)) throw new Error("explicit profile required");
    if (!sink || typeof sink !== "object") throw new Error("explicit renderer sink required");
    this.#version = version;
    this.#profile = profile;
    this.#sink = sink;
    if (reply !== undefined && typeof reply !== "function") throw new TypeError("invalid reply sink");
    this.#reply = reply;
  }
  get sequence() { return this.#sequence; }
  get version() { return this.#version; }
  #die(error) { this.#failed = true; throw error instanceof Error ? error : new Error(String(error)); }
  #header() {
    const v = new DataView(this.#buffer.buffer);
    const op = v.getUint32(0, true);
    const size = v.getUint32(4, true);
    const def = commands.get(op);
    const validProfile = this.#profile === "gles1" ? op >= 0x400 && op < 0x800 :
      this.#profile === "gles2" ? op >= 0x800 && op < 0x1000 :
      this.#profile === "opengles" ? (op >= 0x800 && op < 0x1000) || op === 10003 || op === 10028 || (op >= 10008 && op <= 10018) : op === 0x2722;
    if (!def || !validProfile) throw new Error("unsupported opcode " + op);
    const expected = 8 + def[1] + (this.#version ? 8 : 0);
    if (size !== expected || size > this.#buffer.length) throw new Error("invalid packet length");
    this.#size = size;
  }
  #dispatch() {
    const v = new DataView(this.#buffer.buffer, 0, this.#size);
    const op = v.getUint32(0, true);
    const [wireName, payload, type] = commands.get(op);
    const name = this.#profile === "renderControl" && op === 10018 ? "postColorBuffer" : wireName;
    const checked = this.#version === 1;
    if (this.#version) {
      if (v.getUint32(8 + payload, true) !== reverseBits32(8 + payload) ||
          v.getUint32(12 + payload, true) !== this.#wireSequence) throw new Error("invalid checksum or sequence");
    }
    const args = [];
    for (let i = 8; i < 8 + payload; i += 4) {
      args.push(type === "f" ? v.getFloat32(i, true) : type === "i" ? v.getInt32(i, true) : v.getUint32(i, true));
    }
    if (type === "rcstr") {
      // Only the implemented transport capability is advertised. Never claim
      // GLES extensions or full EGL support that this device does not supply.
      const [pname, outputSize, bufferSize] = args;
      if (pname !== 0x1f03 || outputSize !== bufferSize || outputSize > 4096) throw new Error("unsupported RenderControl string query");
      const str = new TextEncoder().encode("ANDROID_EMU_CHECKSUM_HELPER_v1\0");
      const out = new Uint8Array(outputSize + 4);
      if (outputSize >= str.length) {
        out.set(str);
        this.#advertised = true;
      }
      new DataView(out.buffer).setInt32(outputSize, outputSize >= str.length ? str.length : -str.length, true);
      this.#sendReply(out);
    } else if (type === "rcselect") {
      if (this.#selected || !this.#advertised || this.#version !== 0 || args[1] !== 0 || ![0,1].includes(args[0])) throw new Error("invalid checksum negotiation");
      this.#selected = true;
      this.#version = args[0];
    } else {
      if (typeof this.#sink[name] !== "function") throw new Error("unimplemented host command " + name);
      if (type === "q" || type === "rcu") {
        if (!this.#reply) throw new Error("query requires explicit reply transport");
        const value = this.#sink[name](...args);
        if (!Number.isInteger(value) || value < 0 || value > 0xffffffff) throw new Error("invalid renderer query result");
        const reply = new Uint8Array(4);
        new DataView(reply.buffer).setUint32(0, value, true);
        this.#sendReply(reply);
      } else this.#sink[name](...args);
    }
    if (checked) this.#wireSequence = (this.#wireSequence + 1) >>> 0;
    this.#sequence = (this.#sequence + 1) >>> 0;
    this.#used = 0;
    this.#size = 0;
  }
  #sendReply(data) {
    if (!this.#reply) throw new Error("query requires explicit reply transport");
    const reply = new Uint8Array(data.length + (this.#version ? 8 : 0));
    reply.set(data);
    if (this.#version) {
      const v=new DataView(reply.buffer);
      v.setUint32(data.length, reverseBits32(data.length), true);
      v.setUint32(data.length+4, this.#replySequence, true);
    }
    this.#reply(reply);
    if (this.#version) this.#replySequence = (this.#replySequence + 1) >>> 0;
  }
  // A connection owns one decoder. Input may be arbitrarily fragmented or
  // coalesced. Memory stays bounded by the largest supported packet (32 bytes).
  push(bytes) {
    if (this.#failed || this.#finished) throw new Error("decoder closed");
    if (!(bytes instanceof Uint8Array)) return this.#die(new TypeError("Uint8Array required"));
    try {
      let i = 0;
      while (i < bytes.length) {
        const need = (this.#size || 8) - this.#used;
        const n = Math.min(need, bytes.length - i);
        this.#buffer.set(bytes.subarray(i, i + n), this.#used);
        i += n;
        this.#used += n;
        if (!this.#size && this.#used === 8) this.#header();
        if (this.#size && this.#used === this.#size) this.#dispatch();
      }
    } catch (error) { this.#die(error); }
  }
  finish() {
    if (this.#failed || this.#finished) throw new Error("decoder closed");
    if (this.#used !== 0) this.#die(new Error("truncated packet"));
    this.#finished = true;
    return this.#sequence;
  }
}
