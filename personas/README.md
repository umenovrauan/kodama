# Personas

A persona is the assistant who talks to you while you drive. Each persona is a folder here.
Personas are not stored in git: add your own.

```
personas/
  <name>/
    voice/
      <language>/
        brake_later.wav
        ...
```

Run it:

```sh
coach -persona <name> -lang <language>
```

Without flags the first persona and its first language are used. Without personas the coach only prints text.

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
