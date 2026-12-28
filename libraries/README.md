# Libraries of slogic

Thin layers between Go modules of the go*go family and slogic: each says which functions a program sees, with which types,
and what the user reads when the data does not fit. The work itself is done by the wrapped module, which knows nothing about
slogic. They form a Go module of their own, so the language does not depend on them, and a program holds only those it names.

```
library barcode;                       // app.slogic

on click in [Draw] {                   // the script of a window
  [Preview] = barcode.qr([Number]);
}
```

How they get into a program, and how to write a library of your own: [docs/libraries.md](../docs/libraries.md). Error codes:
[docs/errors.md](../docs/errors.md).

## barcode

Barcodes as pictures, over [gobarcodego](https://github.com/polestorm/gobarcodego). Example:
[examples/barcodes](../examples/barcodes).

One function for each kind of barcode takes a text and gives an SVG picture as a `file`:

| Function | Barcode | Text |
|---|---|---|
| `qr`, `dataMatrix`, `pdf417` | QR Code, Data Matrix, PDF417 | any |
| `code128` | Code 128 | ASCII |
| `ean13`, `ean8`, `upca`, `itf14` | EAN-13, EAN-8, UPC-A, ITF-14 | digits, with the check digit or without it |
| `gs1qr`, `gs1DataMatrix`, `gs1128` | GS1 QR Code, GS1 DataMatrix, GS1-128 | GS1 elements: `(01)09506000134352(10)AB-12` |

The others take the name of the kind as a text, in any case of letters:

| Function | Result |
|---|---|
| `svg(kind: text, text: text, millimetres: decimal): file` | the picture with the width of one module in millimetres, 0.1–10 |
| `png(kind: text, text: text, pixels: int): file` | a PNG picture with the width of one module in pixels, 1–40 |
| `fits(kind: text, text: text): bool` | whether the barcode takes the text; for rules |
| `caption(kind: text, text: text): text` | the text to print under a linear barcode, with the check digit; empty for the others |

A text the barcode does not take stops the event with a message for the user, in English or Polish. The library does not read
barcodes and does not draw the text under the bars. Colours, the error correction level and forced sizes are not available.
