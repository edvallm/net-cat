# TCP Chat - NetCat Clone in Go

A project that reimplements NetCat as a **multi-client TCP group chat server** in Go.

## 📦 Features

- TCP connection between server and multiple clients (1:N)
- Name requirement to join the chat
- Join/leave notifications to all clients
- Clients can:
  - Change their name with `/name`
  - Join or create groups with `/join`
  - See all groups with `/groups`
  - See their current group with `/whereami`
  - List users in current group with `/who`
  - View help with `/help`
  - Clear terminal with `/clear`
  - Quit with `/quit`
- Each group has:
  - Its own message history
  - Automatic logging per group **per day** in `chatlog/<group>/<YYYY-MM-DD>.txt`
- Max 10 connected clients
- Usage instruction handling
- Supports multiple groups in parallel
- Auto message timestamping
- **Optional color mode** with `--color` or `-c` flag
- Each user is assigned a **unique color**

## 🚀 Usage

### Run server:

```bash
go run . [port] [--color|-c]

go run .                # Default port 8989
go run . 2525           # Custom port 2525

go run . --color        # Default port (8989) with colored output
go run . -c             # Same as above, short flag

go run . 2525 --color   # Custom port with colored output
go run . 2525 -c        # Same as above, short flag
```

### Connect client:

```bash
nc <server-ip> <port>
```

Example:

```bash
nc localhost 8989
```

### Usage Validation:

```bash
go run . 2525 localhost
# Output: [USAGE]: ./TCPChat $port [--color|-c]
```

## 📂 Log Directory Structure

```
chatlog/
├── general/
│   ├── 2025-07-28.log
│   └── ...
├── music/
│   ├── 2025-07-28.logs
│   └── ...
```

## 🧠 Implemented Commands

| Command        | Description                          |
|----------------|--------------------------------------|
| `/name`        | Change your username                 |
| `/join`        | Switch or create group chat          |
| `/groups`      | View all existing groups             |
| `/whereami`    | Show your current group              |
| `/who`         | List users in current group          |
| `/help`        | Show help message                    |
| `/clear`       | Clear terminal screen                |
| `/quit`        | Exit the chat                        |

## ✅ Project Requirements Coverage

- [x] Multi-client TCP server with max 10 clients
- [x] Message format: `[YYYY-MM-DD HH:MM:SS][username]: message`
- [x] All clients receive messages from others
- [x] Chat history shown to new clients
- [x] Join/leave announcements
- [x] Command interface (/name, /join, /groups, etc.)
- [x] Organized logging per group per day
- [x] Good concurrency practices with goroutines and mutexes
- [x] Only allowed Go packages used
- [x] Optional color mode with `--color` or `-c`

## 👨‍💻 Tech Stack

- Go (net, sync, time, bufio, etc.)
- Plain terminal (nc)
- Linux/Unix tested

## 📜 License

This project is licensed under the [MIT License](LICENSE).