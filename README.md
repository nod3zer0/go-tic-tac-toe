# Tic Tac Toe

This project implements a tic tac toe multiplayer game variation.

## Team members

- Jakub Suchánek (524721) - @xsuchan5
- Stanislav Zeman (524881) - @xzeman7
- Šimon Brauner (525160) - @xbrauner
- René Češka (524992) - @xceska3

## Assignment

The projects assignment can be found under the
[RedHat assignments](https://gitlab.fi.muni.cz/pv260/RedHat/assignments/-/blob/main/ASSIGNMENT-01.md?ref_type=heads)
project.

## Prerequisites

- Go 1.24.1 or higher
- GNU Make

## How to build

1. Open a terminal or command prompt.
2. Navigate to the project directory:
   ```sh
   cd path/to/tictactoe
   ```
3. Build the project using `make`:
   ```sh
   make build
   ```
4. The executable will be located in the `bin` directory:
   ```sh
   ./bin/tic-tac-toe
   ```

## Usage

For detailed usage instructions, command-line options, and gameplay commands, refer to the [User Guide](./USER_GUIDE.md).

## Additional commands

### Lint the code

To lint the code using `golangci-lint`, run:
```sh
make lint
```

### Run tests

To run the tests with race detection and coverage report, run:
```sh
make test
```

