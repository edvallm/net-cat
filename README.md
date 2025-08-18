# Net-Cat

A TCP Chat Server.

---

## Features

- Multi-client TCP server with default max 10 clients
- Commands: `/name`, `/join`, `/groups`, `/whereami`, `/who`, `/help`, `/clear`, `/quit`
- Per-group message history and daily logs in `chatlog/<group>/<YYYY-MM-DD>.log`
- Optional ANSI color mode for system and user prefixes
- Unique color assigned to each user

---

## Prerequisites

- Go 1.24 or later installed
- A Unix-compatible terminal (Linux, macOS, WSL)

---

## Usage Overview

You’ll typically use **two separate terminal windows**:

1. **Terminal 1** – Start the server:
   ```bash
   go run . [$port] [--maxclients | -m <value>] [--color | -c]
   ```

   - `<port>`: TCP port for the server to listen on (default: `8989`). Range: 1–65535.
   - `--maxclients <value>`, `-m <value>`: max allowed clients to connect (default: 10). 0 results in unlimited connections.
   - `--color`, `-c`: enable ANSI-colored system messages and user prefixes.

2. **Terminal 2** – Connect the client:
   ```bash
   nc <host> <port>
   ```

---

### Examples

```bash
go run .
# → listens on port 8989, no color

go run . 2525
# → listens on port 2525, no color

go run . --color
# → listens on port 8989, color enabled

go run . -c 3030
# → listens on port 3030, color enabled

go run . 8080 -m 20
# → listens on port 8080, 20 max clients

go run . --maxclients 55 6969 --color
# → listens on port 8080, 55 max clients, color enabled
```

### Tests

You can run the tests for the server using the following command:
```bash
go test -v ./...
```

To run the tests and see the coverage of each statement you can use the script:
```bash
./test-and-coverage.sh
```

---

## Commands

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
