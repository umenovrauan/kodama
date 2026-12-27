# Personas

A persona is the assistant who talks to you while you drive. Each persona is a folder here.
Personas are not stored in git: add your own.

```
personas/
  <name>/
    avatar.png
    voice/
      <language>/
        brake_later.wav
        ...
```

Run it:

```sh
coach -persona <name> -lang <language>
```

Without flags the first persona and its first language are used. Without personas there is no voice and the default robot is shown.

Overlay flags: `-corner top-left|top-right|bottom-left|bottom-right`, `-overlay=false` to hide it.
Drag the assistant with the left mouse button to move it. The place is remembered, `-corner` overrides it.
Check a persona without the game:

```sh
laps play -voice <language> -overlay <file.csv>
```

## Phrases

| File | When it is said | Example |
|---|---|---|
| `brake_later.wav` | before a corner, you braked too early last lap | Brake later. |
| `brake_earlier.wav` | before a corner, you braked too late last lap | Brake earlier. |
| `more_speed.wav` | before a corner, you were too slow last lap | Carry more speed. |
| `earlier_throttle.wav` | before a corner, you were late on throttle last lap | Throttle earlier. |
| `praise.wav` | you improved your best lap | Not bad. |
| `<track>_<corner>.wav` | before the advice, for example `monza_6.wav` | Lesmo one. |

Track ids and corner numbers: `laps tracks`, `laps tracks monza`.
Only corners with a braking point get hints. On Monza these are 1, 4, 6, 7, 8 and 11.

Missing files are skipped, so you can start with a few phrases.

## Audio

- WAV, 16-bit PCM, mono or stereo. MP3 does not work.
- Corner name plus advice should fit in 3 seconds: hints start 4 seconds before the braking point.
- Use only voices you have the right to use.

## Avatar

`avatar.png` is one image with a transparent background, split into 8 equal cells: 4 columns, 2 rows.

| Row | Cell 1 | Cell 2 | Cell 3 | Cell 4 |
|---|---|---|---|---|
| 1, blinking | eyes open | eyes half closed | eyes closed | eyes half closed |
| 2, talking | mouth closed | mouth slightly open | mouth open | mouth round, "o" |

- Cells are tall, 1:2. A good size is 2048x2048, so each cell is 512x1024.
- Keep the character in the same place and at the same size in every cell, only the eyes and the mouth change.
- The mouth follows the loudness of the voice files.
- Without `avatar.png` the default robot is used.
- Use only art you have the right to use.
