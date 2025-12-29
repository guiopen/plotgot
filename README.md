Setup:
  - Install golang 1.25
  - Install node 22
  - Install wails with `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
  - Install required dependencies pointed out by `wails doctor`
    - If on linux and `libwebkit2gtk-4.0-dev` is not available, install `libwebkit2gtk-4.1-dev` instead and run wails with `-tags webkit2_41` 