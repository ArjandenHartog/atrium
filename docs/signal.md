# Signal

The Signal connector ([mautrix-signal](https://github.com/mautrix/signal)) works in Atrium, but it is not in the normal build. Its encryption comes from [libsignal](https://github.com/signalapp/libsignal), a Rust library, so the core needs a C compiler for it. The rest of the core is pure Go (`CGO_ENABLED=0`), which is why one computer can build it for every system. Signal is therefore behind the build tag `signal`: without it the network is listed as "Coming later" and nothing else changes.

## Windows

You need Go, Rust (rustup, stable), git, and Visual Studio 2022 or its Build Tools with "Desktop development with C++". Then:

```powershell
powershell -ExecutionPolicy Bypass -File core\scripts\build-signal.ps1
```

The script gets the other tools (portable, checked by SHA-256, nothing is installed), builds libsignal as `signal_ffi.dll` and the core against it. The first run takes about ten minutes and 3 GB in `%LOCALAPPDATA%\atrium-signal-build`; later runs only build the core. The result is `core/bin/atriumd.exe` and `core/bin/signal_ffi.dll`. Keep the two together: the core does not start without the DLL. `npm run dev` and `npm run dist` pick both up.

## macOS and Linux

Not tested yet. In principle: build `libsignal_ffi.a` of the version in `pkg/libsignalgo/signalversion` of the Go module (`cargo build -p libsignal-ffi --release` in a checkout of libsignal), then

```sh
cd core
CGO_ENABLED=1 LIBRARY_PATH=/path/to/libsignal/target/release \
  go build -trimpath -tags signal,goolm -o bin/atriumd ./cmd/atriumd
```

## Tests

`go test -tags signal,goolm ./internal/bridges` with the same environment also starts the Signal connector. `go test -tags signal,goolm go.mau.fi/mautrix-signal/pkg/libsignalgo` runs the encryption tests against the library you built.

## Releases

The release workflow does not build with Signal. That needs a native job per system instead of one cross compile, and is a decision for the maintainers.

## Updates

An Atrium you installed from your own build updates itself like any other, and the official versions have no Signal yet. Turn off "Update automatically" (Settings, About) in an installer you made with Signal, or your Signal chats stop coming in after the next update. They are not lost: a build with Signal picks them up again.

## Good to know

- You link Atrium like Signal Desktop: on your phone, Settings, Linked devices, Link a new device. Signal allows a limited number of linked devices.
- A linked device starts with the history your phone offers while linking; what is not offered stays on the phone.
- View-once photos and videos are not kept. The chat shows that there was one.
