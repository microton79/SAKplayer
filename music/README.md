# Mounted Music Library (`music/`)

Real demoscene tracker modules, free to download from **Modland** (`https://ftp.modland.com/pub/modules/`) —
the public module archive that mirrors the scene's own collections. Pulled 2026-12-31.

SAKplayer can load this folder in two ways:

1. **Pull Folder** (Simple Mode) / **Advanced → Folders & Library**: enter `music/` (page-relative, so it
   works at `/`, `/sakplayer/` or any sub-path) or `music/manifest.json`. All 20 tracks are fetched into
   IndexedDB (`ChromaTrackDB`) and queued.
2. **Docker / nginx**: `nginx.conf` enables `autoindex on;` for `/music/`, so the same URL works there.

## Provenance

| File | Format | Author (handle) | Modland path |
|---|---|---|---|
| Purple Motion - ASM 94 Invitation.mod | ProTracker MOD | Purple Motion / Future Crew | `Protracker/Purple Motion/asm 94-invitation.mod` |
| Purple Motion - Soul-O-Matic.mod | ProTracker MOD | Purple Motion / Future Crew | `Protracker/Purple Motion/soul-o-matic.mod` |
| Jogeir Liljedahl - A Magic Touch.mod | ProTracker MOD | Jogeir Liljedahl / Melon Dezign | `Protracker/Jogeir Liljedahl/a magic touch.mod` |
| Dr. Awesome - 10 Feet Away.mod | ProTracker MOD | Dr. Awesome / Crusaders | `Protracker/Dr. Awesome/10 feet away.mod` |
| Purple Motion - Rainbow Jek.xm | FastTracker 2 XM | Purple Motion | `Fasttracker 2/Purple Motion/rainbow jek.xm` |
| Purple Motion - Geopod the Barbarian.xm | FastTracker 2 XM | Purple Motion | `Fasttracker 2/Purple Motion/geopod - geopod the barbarian.xm` |
| Skaven - 2nd Reality.s3m | Scream Tracker 3 | Skaven / Future Crew | `Screamtracker 3/Skaven/2nd reality.s3m` |
| Skaven - Amazonas.s3m | Scream Tracker 3 | Skaven | `Screamtracker 3/Skaven/amazonas.s3m` |
| Skaven - Crystal Dragon.s3m | Scream Tracker 3 | Skaven | `Screamtracker 3/Skaven/crystal dragon.s3m` |
| Purple Motion - Fracture in Space.stm | Scream Tracker 2 | Purple Motion | `Screamtracker 2/Purple Motion/fracture in space.stm` |
| Necros - Winter's Dream.it | Impulse Tracker | Necros / Five Musicians | `Impulsetracker/Necros/winter's dream.it` |
| Necros - Traxinspace Station.it | Impulse Tracker | Necros | `Impulsetracker/Necros/traxinspacestation.it` |
| Basehead - Pretzel Pete.it | Impulse Tracker | Basehead | `Impulsetracker/Basehead/pretzel pete (nuclear).it` |
| Purple Motion - Drop Mania.it | Impulse Tracker | Purple Motion | `Impulsetracker/Purple Motion/drop mania.it` |
| Kleeder - Midnight Dance.mptm | OpenMPT MPTM | Kleeder | `OpenMPT MPTM/Kleeder/midnight dance.mptm` |
| Pigu - Nightfall.mptm | OpenMPT MPTM | Pigu | `OpenMPT MPTM/Pigu/nightfall.mptm` |
| Bilbo - On Our Way.669 | Composer 669 | Bilbo | `Composer 669/Bilbo/on our way.669` |
| Basehead - High Velocity.mmd0 | OctaMED MMD0 | Basehead | `OctaMED MMD0/Basehead/high velocity.mmd0` |
| Captain - Hurricane.okt | Oktalyzer | Captain | `Oktalyzer/Captain/hurricane.okta` |
| Alternate Prism - East Wind Stream.mtm | Multitracker | Alternate Prism | `Multitracker/Alternate Prism/east wind stream.mtm` |

## Built-in demo chips

Nine of these files back the Simple-Mode demo chips (Trackers and Amiga & DOS rows), so the front door plays
real scene music instead of synthesised stand-ins: `Soul-O-Matic`, `2nd Reality`, `Rainbow Jek`,
`Winter's Dream`, `Nightfall`, `High Velocity`, `Hurricane`, `East Wind Stream`, `On Our Way`. Each chip
fetches its module from `music/` on click and falls back to the offline synth demo when the folder is absent
(delete `music/` and every chip still plays), so the zero-dependency rule holds.

## Licensing

The music and samples remain the property of their authors. These files are distributed by the scene for
free listening/demoscene use; Modland and the original trackers hosted them publicly. They are kept out of
version control (see `.gitignore`) and are **not** required for SAKplayer to boot — delete this folder and
every built-in demo still plays. If you redistribute SAKplayer itself, ship only `README.md` and
`manifest.example.json`, or check each author's terms first.
