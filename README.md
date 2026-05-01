NOTICE:
This is a prototype of a writing app, and its development is currently paused in favor of https://github.com/guiopen/auto-scanlator (my graduation thesis), the wails local backend is mostly finished, but the frontend is a vibecoded mess for the most part. I will get back to this projec once I finish my degree.

Set:
  - Install golang 1.25
  - Install node 22
  - Install wails with `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
  - Install required dependencies pointed out by `wails doctor`
    - If on linux and `libwebkit2gtk-4.0-dev` is not available, install `libwebkit2gtk-4.1-dev` instead and run wails with `-tags webkit2_41` 
