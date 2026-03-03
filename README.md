# Polycat 🐱

Polycat is a modern, terminal-based reverse shell multiplexer and listener built with Go and Bubble Tea. It allows you to manage multiple incoming TCP connections (shells) in a sleek, split-pane TUI.

<img src="https://github.com/servusdei2018/polycat/raw/main/assets/screenshot.png">

## Features

- **Multi-session Management**: Handle multiple reverse shells simultaneously.
- **Split-Pane TUI**: Interactive session list on the left, active terminal on the right.
- **Autorun Scripts**: Automatically send a series of commands to every new session upon connection.
- **Session Transcripts**: Save every session's input and output to searchable log files.
- **Cross-Platform**: Compiles to a single binary for Linux, macOS, and Windows.

## Getting Started

### Installation

Ensure you have Go installed, then clone and build:

```bash
git clone https://github.com/servusdei2018/polycat.git
cd polycat
make build
```

This will produce a `polycat` binary in the `bin/` directory.

### Usage

Start the listener:

```bash
./bin/polycat listen -p 4444
```

Connect to it from a remote machine:

```bash
nc <your-ip> 4444
```

### Advanced Options

- **Autorun**: Execute a script on connection.
  ```bash
  ./bin/polycat listen -a setup.txt
  ```
- **Logging**: Save transcripts to a directory.
  ```bash
  ./bin/polycat listen -l ./logs
  ```
- **Custom Port**: Use a specific port.
  ```bash
  ./bin/polycat listen -p 8080
  ```

## Development

### Makefile Commands

- `make build`: Build the project.
- `make clean`: Remove build artifacts.
- `make run`: Build and run the listener on default port 4444.

## Contributing

Contributions are welcome! Please feel free to submit a Pull Request.

## License

This project is licensed under the MIT License. See `LICENSE` for details.