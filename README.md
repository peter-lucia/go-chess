# Go Play Chess

A chess engine written in go with a frontend written in js.

![Go Play Chess](images/go_chess_2.png)


### Getting Started

Run via

```shell
make run
```

or

```shell
make compile-and-run
```

Open a browser to [http://localhost:8080](http://localhost:8080) to play!

### Playing against the computer

Choose a side from the menu and press **New Game**. Moves come from the
[chess-cutoff](../chess-cutoff) engine, which should sit next to this folder and
be built with `cargo build --release`.

| setting | default | |
|---|---|---|
| `CHESS_MOVETIME` | `1s` | thinking time per move; lower is weaker |
| `CHESS_ENGINE` | `../chess-cutoff/target/release/chess-cutoff` | any UCI engine |
| `CHESS_NETWORK` | `../chess-cutoff/runs/main/seed2/deep-tolerant4.nnue` | trained network |

For example, `CHESS_MOVETIME=10ms make run` for an easier game. Castling and en
passant aren't supported, by you or the computer.

### TODO

- [ ] Convert Pawns To Selection
- [ ] Robust Checkmate Detection
- [ ] Stalemate detection
- [ ] Save game state
- [ ] Export game state
- [ ] Settable move timers