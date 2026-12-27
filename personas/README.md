# Personas

A persona is the assistant who talks to you while you drive. Each persona is a folder here.

| Persona | Voice |
|---|---|
| `amber` | English |
| `hana` | Japanese |
| `saule` | Kazakh |
| `vera` | Russian |

You can add your own. New folders are ignored by git, so your persona stays on your computer.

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

Without flags the persona chosen last time is used, or the first one. Without personas there is no voice and no avatar, only text.

Overlay flags: `-corner top-left|top-right|bottom-left|bottom-right`, `-overlay=false` to hide it.
Drag the assistant with the left mouse button to move it. The place is remembered, `-corner` overrides it.
Right-click the assistant for the menu: personas and exit. The choice is remembered, `-persona` and `-lang` override it.
You can also close `kodama` from the taskbar.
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
- Make the files loud, or the engine will drown them: about -10 LUFS. With ffmpeg:

  ```sh
  ffmpeg -i in.wav -af "acompressor=threshold=-24dB:ratio=3:attack=3:release=80:makeup=2,volume=11dB,alimiter=limit=0.89:level=disabled" -c:a pcm_s16le out.wav
  ```
- Use only voices you have the right to use.

## Avatar

`avatar.png` is one image with a transparent background, split into 8 equal cells: 4 columns, 2 rows.

| Row | Cell 1 | Cell 2 | Cell 3 | Cell 4 |
|---|---|---|---|---|
| 1, blinking | eyes open | eyes half closed | eyes closed | eyes half closed |
| 2, talking | mouth closed | mouth slightly open | mouth open | mouth round, "o" |

- Cells are tall, from 2:3 to 1:2. A good size is 1152x864 or more.
- Keep the character in the same place and at the same size in every cell, only the eyes and the mouth change.
- The mouth follows the loudness of the voice files.
- Without `avatar.png` the persona is not in the menu. Run it with `-persona`: only text is shown, close `kodama` from the taskbar.
- Use only art you have the right to use.
