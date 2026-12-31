# SAKplayer Supported Formats Matrix (69 Formats)

> **Engine note (T7.1):** every Tier-1 tracker extension is *rendered* by the shipped
> libopenmpt WASM core (`plugins/libopenmpt/`) when it is available — real module playback,
> not a synthesized approximation. The pure-JS parsers below remain the guaranteed offline
> fallback and supply the metadata/HUD when the core is disabled or unavailable.

## Tier 1 — Pure-JS Trackers & Containers
| Extension(s) | Format / Origin | Magic / Header Marker | Hardware Target |
| :--- | :--- | :--- | :--- |
| `.mod`, `.m15`, `.stk`, `.nst` | ProTracker / SoundTracker / NoiseTracker | `M.K.`, `M!K!`, `FLT4`, `4CHN`, `8CHN` @ `+1080` (or 15-sample fallback) | Amiga Paula |
| `.s3m` | Scream Tracker 3 | `SCRM` @ `+44` | PC DAC / OPL |
| `.xm` | FastTracker II | `Extended Module:` @ `+0` | PC Software Mix |
| `.it`, `.mptm` | Impulse Tracker / OpenMPT | `IMPM` @ `+0` | PC Software Mix |
| `.umx` | Unreal Engine Music Container | `C1 83 2A 9E` + scans embedded `IMPM`/`Extended`/`SCRM`/`M.K.` | Container Extractor |
| `.mtm`, `.669`, `.stm`, `.stx` | MultiTracker, Composer 669, ST2 | `MTM`, `if`/`JN`, `!Scream!` | GUS / DOS DAC |
| `.med`, `.mmd0`, `.mmd1` | OctaMED | `MMD0`–`MMD3` @ `+0` | Amiga Paula |
| `.okt`, `.ult`, `.far`, `.ptm`, `.dsm`, `.dbm`, `.amf`, `.gdm`, `.psm` | Amiga & DOS Extended Trackers | `OKTASONG`, `MAS_UTrack`, `FAR`, `PTMF`, `RIFF/DSMF`, `DBM0`, `AMF`, `GDM`, `PSM` | Amiga / DOS |
| `.ahx`, `.thx` | Abyss Highest eXperience | `THX\0` / `THX\1` | Amiga Chip Synth |

## Tier 2 — Pure-JS AdLib YM3812 OPL2 FM
| Extension(s) | Format | Notes |
| :--- | :--- | :--- |
| `.dro` | DOSBox Raw OPL (`DBRAWOPL`) | v0.1 / v2.0 OPL register capture |
| `.imf`, `.wlf` | id Software Music Format | 4-byte `[reg, val, delayLo, delayHi]` parsed directly to 2-op FM voices |
| `.hsc`, `.rad`, `.cmf`, `.lds` | HSC, Reality AdLib, Creative Music (`CTMF`), Loudness | Routed to 9-ch YM3812 FM synth + live OPL2 register monitor |

## Tier 3 — Pure-JS Retro Consoles & Exotic Chiptunes
| Extension(s) | Platform / Chip | Special Features |
| :--- | :--- | :--- |
| `.sid` | Commodore 64 (`PSID` / `RSID`, MOS 6581/8580) | Multi-subsong header detection & switcher |
| `.nsf` | NES (`NESM\x1a`, Ricoh 2A03 APU) | Multi-subsong header detection & switcher |
| `.sap` | Atari 8-Bit POKEY | ASCII `NAME` header extraction |
| `.vgm`, `.vgz` | Sega / Arcade (`Vgm `, SN76489 / YM2612) | `.vgz` transparently gunzipped via `DecompressionStream('gzip')` |
| `.ym`, `.psg`, `.vtx`, `.pt3` | Atari ST / ZX Spectrum (AY-3-8910 / YM2149) | Exotic AY/YM tracker & register formats |
| `.s98` | NEC PC-98 / PC-88 (YM2203 / YM2608) | Japanese retro PC register log |
| `.spc` | Super Nintendo (`SNES-SPC700`) | Header metadata + S-DSP voice emulation |

## Tier 4 — Pure-JS MIDI, Text Music & Retro PCM
| Extension(s) | Format | Special Features |
| :--- | :--- | :--- |
| `.mid`, `.midi` | Standard MIDI File (SMF 0 & 1) | VLQ delta-times, running status, tempo meta, GM synth + Ch10 drum kit + live Piano Roll |
| `.rtttl` | Nokia / FPV BLHeli_S Ringtone | Live RTTTL Studio with **FPV Quad BLHeli_S 4-Motor Harmony**, **Nokia Piezo**, and **Chiptune** modes |
| `.abc`, `.mml` | Text Music Notation | Score tokenizer + polyphonic playback |
| `.8svx` | Amiga IFF 8-Bit Voice | `FORM`/`8SVX` + `VHDR` + `BODY` + Fibonacci-Delta decompression |
| `.voc` | Creative Sound Blaster Voice | Block parser + sample rate divisor decoding |
| `.aiff`, `.aif` | Apple/SGI AIFF | IEEE-80 extended float sample-rate decoder |
| `.au`, `.snd` | Sun / NeXT Audio | Linear 8/16-bit PCM + G.711 u-law companding |

## Tier 5 — Native Browser Audio & Archives
- **Native Hi-Fi:** `.wav`, `.mp3`, `.ogg`, `.opus`, `.flac`, `.aac`, `.m4a`, `.webm` (via `AudioContext.decodeAudioData`)
- **Archive:** `.zip` (Pure-JS STORE + DEFLATE via `DecompressionStream('deflate-raw')`, auto-extracts and saves inner playable tracks to `ChromaTrackDB`)

## Tier 6 — Lazy-Loaded WASM Plugin Formats
- `libopenmpt` — **shipped**: real renderer for the whole Tier-1 tracker family (`.mod`, `.xm`, `.s3m`, `.it`, `.mptm`, `.umx`, `.dbm`, `.dsm`, `.amf`, `.mtm`, `.669`, `.stm`, `.stx`, `.ult`, `.far`, `.ptm`, `.okt`, `.med`, `.gdm`, `.psm`, `.j2b`, `.dmf`, `.mdl`, `.sfx`, `.ice`, `.plm`, `.mt2`); `.mo3` needs extra decoders and falls back to the synthesizer
- `uade`: `.tfmx` (`mdat.*` + `smpl.*`), `.fc`/`.fc13`/`.fc14`, `.dmu`, `.hvl`, `.cust`, `.hip`
- `zxtune`: `.sndh`, `.sc68`, `.psf`/`.psf1`/`.psf2`, `.usf`, `.gsf`, `.2sf`, `.dsf`, `.ssf`, `.cop`, `.rmt`, `.fur`, `.ftm`
- `adplug`: `.a2m`, `.sa2`, `.cff`, `.amd`, `.rol` (+ `.bnk`), `.d00`, `.rix`, `.laa`, `.sci`
- `vgmstream`: `.adx`, `.brstm`, `.bfwav`, `.bcwav`, `.ast`, `.hps`, `.dsp`, `.ads`, `.ss2`
