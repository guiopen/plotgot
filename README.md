NOTICE:
This is a prototype of a writing app, and its development is currently paused in favor of https://github.com/guiopen/auto-scanlator (my graduation thesis), the wails local backend is mostly finished, but the frontend is a vibecoded mess for the most part. I will get back to this projec once I finish my degree.

Set:
  - Install golang 1.26
  - Install node 22 (with npm)
  - Install wails with `go install github.com/wailsapp/wails/v3/cmd/wails3@v3.1.0`
  - Install required dependencies pointed out by `wails3 doctor`
    - On linux, install `libgtk-4-dev` and `libwebkitgtk-6.0-dev` (wails v3 uses GTK4 + WebKitGTK 6.0)
  - Run `wails3 dev` to develop and `wails3 build` to build
