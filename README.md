# ray_bomber

A multiplayer bomberman remake.

## Lives and bonuses

Each round starts with three lives per player. A blast costs one life, even if
the player stays in it or crosses several cells of the same chain reaction.
Players who lose their last life spectate the rest of the round.

On the default randomly generated map, each destroyed crate has a 40% chance
to reveal a pickup. All seven types are equally likely. On maps loaded with
`-map-dir`, the file specifies the exact contents of every crate. Walking onto
a pickup after the blast clears consumes it. Lowercase map symbols denote penalties.

| Tile | Effect for the rest of the round |
|---|---|
| B / b | Increase / decrease the simultaneous bomb limit by one (minimum one) |
| R / r | Increase / decrease blast range by one tile (minimum one) |
| S / s | Speed up / slow down by removing / adding one tick between steps (minimum one tick) |
| + | Restore one life up to three. At full health the pickup is still consumed. |

Bomb limit and range changes apply to future placements. Active bombs keep
their original range and fuse.

The server stacks ability upgrades with the Decorator pattern. It tracks lives
separately because damage can also reduce them. World snapshots carry each
player's current stats and the visible bonus tiles.

## Game artwork

`client/assets/Tiles.png` contains one horizontal row of 12 sprites in the
order of the client's `Tile` enum. Use a 192 × 16 px PNG with 16 × 16 px
sprites. The client draws each sprite at 48 × 48 px using nearest-neighbor
sampling.

`client/assets/Player.png` is a 16 × 16 px grayscale sprite with transparency.
The renderer multiplies it by each player's lobby color and draws it over
the tile at the same 3× scale. Rebuild the client after editing either PNG
to copy it beside the executable.

## Build requirements

* Go 1.26
* CMake 4.3
* protobuf compiler with go plugin
* vcpkg and Visual Studio 2026 (on Windows)

## Initial setup

### Windows client dependencies

Run these commands in PowerShell to install vcpkg and Protobuf. Skip cloning and bootstrapping if you already have vcpkg installed.

```powershell
git clone https://github.com/microsoft/vcpkg.git C:\dev\vcpkg
& C:\dev\vcpkg\bootstrap-vcpkg.bat
& C:\dev\vcpkg\vcpkg.exe install protobuf:x64-windows
```
### Server code-generation tools

Install the Go generator:
```shell
go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
```

## Building the client

### Windows

Configure, build, and launch from PowerShell:
```powershell
cd client
cmake --preset windows-vcpkg
cmake --build --preset debug
.\bin\Windows\Debug\ray_bomber.exe
```

### Linux

Navigate to the client directory.
```shell
cd client
```

Build the client.
```shell
cmake --build build
```

Start the client via the compiled binary.
```shell
./bin/Linux/Debug/ray_bomber
```

## Building the server

### Windows and Linux

```shell
cd server
go mod download
go generate
go run server.go
```

### Playing on the same network

By default, the server accepts connections only from this computer (`127.0.0.1:6769`).
To listen on all IPv4 interfaces, run `go run server.go --listen` from `server`.
You can combine both options with `go run server.go --listen --map-dir ./maps`.

On the host computer, the client can use `127.0.0.1`. On other devices, open
Settings and enter the host's Wi-Fi or Ethernet IPv4 address in **Server Name**
and `6769` in **Port**. Find the address with `ipconfig` on Windows or
`ip -4 addr` on Linux.

### Custom maps

Run `go run server.go -map-dir ./maps` from `server` to rotate through numbered
text files such as `1.txt`, `2.txt` and `3.txt` in numeric order. Each map has
19 columns and 13 rows. Spaces and tabs between tiles are optional.

| Symbol | Tile |
|---|---|
| `#` | Wall |
| `.` | Floor |
| `P` | Player spawn (exactly four per map) |
| `C` | Empty crate |
| `B`, `R`, `S`, `+` | Crate with a bomb capacity, range, speed or life bonus, respectively |
| `b`, `r`, `s` | Crate with a bomb capacity, range or speed penalty, respectively |

Use `P` for every spawn in older maps. `S` always means a speed bonus.
All crates look identical until destroyed.

## Development

After changing the protocol, regenerate the server code and rebuild the client
together. Run the server tests from `server` with `go generate` and `go test ./...`.

Run the client tests from `client` on Windows with

```powershell
cmake --preset windows-vcpkg -DBUILD_TESTING=ON
cmake --build --preset debug
ctest --test-dir build/vscode -C Debug --output-on-failure
```

### Windows

To generate protobuf code for server use:
```shell
cd ./server
go generate
```

To generate protobuf code for client use:
```shell
cd ./client
cmake --preset windows-vcpkg
cmake --build --preset debug
```

### Linux

To generate protobuf code for server use:
```shell
cd ./server
go generate
```

To generate protobuf code for client use:
```shell
cd ./client
cmake -B build/
cmake --build build --target proto_files
```
