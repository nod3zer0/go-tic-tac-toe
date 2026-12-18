# Go Tic-Tac-Toe

A configurable, terminal-based multiplayer tic-tac-toe game written in Go. Alongside ordinary placement, players can use random placement, swapping, removal, and rollback moves. The implementation separates game orchestration from domain models and services and includes race-enabled tests.

![Application architecture and an example winning board](docs/architecture.svg)

## Features

- Two or more players with configurable symbols
- Custom board sizes and winning-sequence lengths
- Basic, place, swap, remove, and rollback moves
- Input validation and winner detection
- Layered application/domain structure
- Unit and service tests run with Go's race detector

## Architecture

The CLI parses flags and passes standard input/output to the application service. `TicTacToe.Play` orchestrates turns and interprets commands. Domain services coordinate players, moves, and outcomes, while the `Move` interface provides reversible `Apply` and `Revert` operations for each move type.

```text
cmd/tic-tac-toe
  └── application/services: turn loop and input interpretation
      ├── domain/services: players, moves, and outcomes
      └── domain/models: board, coordinates, symbols, and reversible moves
```

## Requirements

- Go 1.24.1 or newer
- GNU Make

## Build and run

```sh
make build
./bin/tic-tac-toe
```

Customize the game with flags:

```sh
./bin/tic-tac-toe -player-count=3 -board-size=5 -winning-sequence=4
```

| Flag | Default | Meaning |
|---|---:|---|
| `-player-count` | `2` | Number of players |
| `-board-size` | `3` | Width and height of the square board |
| `-winning-sequence` | `3` | Matching symbols needed to win |

See the [user guide](USER_GUIDE.md) for gameplay commands.

### Example session

The following real session alternates X and O until X completes the left column:

```sh
printf '0 0\n0 1\n1 0\n1 1\n2 0\n' | ./bin/tic-tac-toe
```

Final board and result:

```text
+-+-+-+
|X|O| |
+-+-+-+
|X|O| |
+-+-+-+
|X| | |
+-+-+-+

Player X wins!
```

The [complete captured session](docs/example-session.txt) is included in the repository.

## Verify

Run the complete test suite with race detection and a coverage profile:

```sh
make test
```

Run linting and build the executable:

```sh
make lint
make build
```

GitHub Actions runs these checks on pushes and pull requests.

## Team and contributions

This project was built collaboratively by **Šimon Brauner, Jakub Suchánek, Stanislav Zeman, and René Češka**.

René's contributions included the main play function, player symbols, remove-move implementation, tests, and documentation. The repository preserves the team's full development history and MIT license.

The original assignment belonged to the Red Hat/FI MUNI PV260 coursework. This public repository is a source migration, not an actively hosted game service.

## Limitations

- Interaction is terminal-only; there is no graphical or network multiplayer interface.
- Place, swap, and remove moves have random behavior, so examples involving them are not deterministic.
- The project is a coursework game engine rather than a production games platform.

## License

[MIT](LICENSE) — copyright the four project authors. See the license file for the complete notice.
