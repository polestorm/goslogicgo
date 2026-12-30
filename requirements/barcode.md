# The library barcode

Decisions: ADR 0001 point 176. Code: `libraries/barcode`.

Status: accepted

| Id | Requirement |
|---|---|
| BAR-001 | Every kind of barcode has a function with its own name that makes an SVG file from a text. The name of the kind in `svg`, `png`, `fits` and `caption` is written in any case of letters. |
| BAR-002 | A text that the barcode does not take or cannot hold gives a message for the user in English and in Polish, with the name of the barcode; `fits` says the same without a message, and `false` for an empty value. |
| BAR-003 | `caption` gives the caption for a linear barcode, with the check digit, and an empty value for a two-dimensional barcode. |
| BAR-004 | `svg` and `png` take the width of a module in millimetres and in pixels; an unknown kind and a size outside the bounds are an error of the program. |
| BAR-005 | A barcode read with a third-party reader gives the text that was written. |
