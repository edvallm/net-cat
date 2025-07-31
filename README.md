# Net-Cat: TCP Chat Server & GUI Client

This repository contains two executables built with Go:

1. **Server** (`server` mode)  
2. **Terminal GUI Client** (`client` mode) using [gocui](https://github.com/jroimartin/gocui)

---

## Prerequisites

- Go 1.24 or later installed  
- Internet connection to fetch dependencies  
- A Unix-compatible terminal (Linux, macOS, WSL)

---

## Fetch Dependencies

```bash
go mod download
```

---

## Usage Overview

You’ll typically use **two separate terminal windows**:

1. **Terminal 1** – Start the server:
   ```bash
   go run . [--color|-c] [--maxclients|-m <value>] [<port>]
   ```

2. **Terminal 2** – Start the GUI client:
   ```bash
   go run . client [--host|-h <host>] [--port|-p <port>]
   ```

Alternatively, you can connect with netcat:
```bash
nc <host> <port>
```

---

## Server (`server` mode)

Launches the multi-client TCP group chat server.

```bash
go run . [--color | -c] [--maxclients | -m <value>] [<port>]
```

- `<port>`: TCP port for the server to listen on (default: `8989`). Range: 1024–65535.  
- `--color`, `-c`: enable ANSI-colored system messages and user prefixes.  
- `--maxclients`, `-m`: set maximum number of simultaneous clients (default: `10`).

### Examples

```bash
go run .
# → listens on port 8989, max clients 10, no color

go run . 2525
# → listens on port 2525, max clients 10, no color

go run . --maxclients 20
# → listens on port 8989, max clients 20, no color

go run . -m 15 3030 -c
# → listens on port 3030, max clients 15, color enabled
```

---

## Client (`client` mode)

Runs the terminal-based GUI client built with gocui.

```bash
go run . client [--host | -h <host>] [--port | -p <port>]
```

- `<host>`: server hostname or IP (default: `localhost`).  
- `<port>`: server TCP port (default: `8989`). Must match the server’s listening port.

### Examples

```bash
go run . client
# → connects to localhost:8989

go run . client --host 127.0.0.1
# → connects to 127.0.0.1:8989

go run . client --port 2525
# → connects to localhost:2525

go run . client -h chat.example.com -p 3030
# → connects to chat.example.com:3030
```

---

## Plain-text Client

You can also connect with **netcat** (no GUI):

```bash
nc <host> <port>
```

Example:

```bash
nc localhost 8989
```

Then follow the on-screen prompts.

---

## Features

- Multi-client TCP server with configurable max clients  
- Commands: `/name`, `/join`, `/groups`, `/whereami`, `/who`, `/help`, `/clear`, `/quit`  
- Per-group message history and daily logs in `chatlog/<group>/<YYYY-MM-DD>.log`  
- Optional ANSI color mode for system and user prefixes  
- Unique color assigned to each user  

---

## Commands (in both server & client)

| Command        | Description                        |
| -------------- | ---------------------------------- |
| `/name NEW`    | Change your username               |
| `/join GROUP`  | Switch or create a chat group      |
| `/groups`      | List all existing groups           |
| `/whereami`    | Show your current group            |
| `/who`         | List users in your current group   |
| `/help`        | Show help menu                     |
| `/clear`       | Clear your terminal screen         |
| `/quit`        | Disconnect and exit                |

---

## Log Directory Structure

```
chatlog/
├── general/
│   ├── 2025-07-28.log
│   └── ...
└── music/
    ├── 2025-07-28.log
    └── ...
```

---

## License

This project is licensed under the [MIT License](LICENSE).
