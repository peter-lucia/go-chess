// Package computer asks an external UCI chess engine for moves.
package computer

import (
	"bufio"
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"
)

const (
	defaultEngine  = "../chess-cutoff/target/release/chess-cutoff"
	defaultNetwork = "../chess-cutoff/runs/main/seed2/deep-tolerant4.nnue"
	defaultTime    = time.Second
)

func setting(name string, fallback string) string {
	if v := os.Getenv(name); v != "" {
		return v
	}
	return fallback
}

// BestMove returns the engine's move, such as "e7e5", for a position in UCI form:
// "fen <FEN>", optionally followed by " moves e2e4 ...".
//
// CHESS_ENGINE, CHESS_NETWORK and CHESS_MOVETIME (e.g. "200ms") override the
// defaults.
func BestMove(position string) (string, error) {
	engine := setting("CHESS_ENGINE", defaultEngine)
	network := setting("CHESS_NETWORK", defaultNetwork)
	moveTime := defaultTime
	if v := os.Getenv("CHESS_MOVETIME"); v != "" {
		d, err := time.ParseDuration(v)
		if err != nil || d < time.Millisecond {
			return "", fmt.Errorf("CHESS_MOVETIME should look like 500ms or 2s, not %q", v)
		}
		moveTime = d
	}
	if _, err := os.Stat(engine); err != nil {
		return "", fmt.Errorf("chess engine not found; run cargo build --release in chess-cutoff: %w", err)
	}

	ctx, cancel := context.WithTimeout(context.Background(), moveTime+5*time.Second)
	defer cancel()
	cmd := exec.CommandContext(ctx, engine)
	stdin, err := cmd.StdinPipe()
	if err != nil {
		return "", err
	}
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return "", err
	}
	if err := cmd.Start(); err != nil {
		return "", err
	}
	defer func() {
		cancel()
		_ = cmd.Wait()
	}()

	fmt.Fprintln(stdin, "uci")
	if _, err := os.Stat(network); err == nil {
		fmt.Fprintf(stdin, "setoption name EvalFile value %s\n", network)
	} else {
		fmt.Println("Trained network not found, so the computer will play much weaker:", err)
	}
	fmt.Fprintf(stdin, "position %s\ngo movetime %d\n", position, moveTime.Milliseconds())

	lines := bufio.NewScanner(stdout)
	for lines.Scan() {
		words := strings.Fields(lines.Text())
		if len(words) >= 2 && words[0] == "bestmove" {
			return words[1], nil
		}
		if len(words) >= 2 && words[0] == "info" && words[1] == "string" {
			fmt.Println("Chess engine:", lines.Text())
		}
	}
	return "", fmt.Errorf("the chess engine stopped without choosing a move")
}
