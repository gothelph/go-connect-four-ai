// Analyze a Connect Four position with negamax and alpha-beta pruning.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strconv"
	"strings"
)

type board [6][7]int8

var order = []int{3, 2, 4, 1, 5, 0, 6}
var directions = [][2]int{{0, 1}, {1, 0}, {1, 1}, {1, -1}}

func drop(b board, c int, p int8) (board, error) {
	if c < 0 || c > 6 {
		return b, fmt.Errorf("column must be 1..7")
	}
	for r := 5; r >= 0; r-- {
		if b[r][c] == 0 {
			b[r][c] = p
			return b, nil
		}
	}
	return b, fmt.Errorf("column %d is full", c+1)
}
func winner(b board) int8 {
	for r := 0; r < 6; r++ {
		for c := 0; c < 7; c++ {
			if b[r][c] == 0 {
				continue
			}
			for _, d := range directions {
				y, x := r+3*d[0], c+3*d[1]
				if y < 0 || y >= 6 || x < 0 || x >= 7 {
					continue
				}
				match := true
				for i := 1; i < 4; i++ {
					if b[r+i*d[0]][c+i*d[1]] != b[r][c] {
						match = false
						break
					}
				}
				if match {
					return b[r][c]
				}
			}
		}
	}
	return 0
}
func legal(b board) []int {
	var out []int
	for _, c := range order {
		if b[0][c] == 0 {
			out = append(out, c)
		}
	}
	return out
}
func heuristic(b board, p int8) int {
	score := 0
	weights := []int{0, 1, 8, 60, 1000}
	for r := 0; r < 6; r++ {
		for c := 0; c < 7; c++ {
			for _, d := range directions {
				y, x := r+3*d[0], c+3*d[1]
				if y < 0 || y >= 6 || x < 0 || x >= 7 {
					continue
				}
				own, opponent := 0, 0
				for i := 0; i < 4; i++ {
					v := b[r+i*d[0]][c+i*d[1]]
					if v == p {
						own++
					} else if v == -p {
						opponent++
					}
				}
				if opponent == 0 {
					score += weights[own]
				}
				if own == 0 {
					score -= weights[opponent]
				}
			}
		}
	}
	return score
}
func search(b board, p int8, depth, alpha, beta int) int {
	if w := winner(b); w != 0 {
		return int(w*p) * (100000 + depth)
	}
	moves := legal(b)
	if len(moves) == 0 {
		return 0
	}
	if depth == 0 {
		return heuristic(b, p)
	}
	best := -1000000
	for _, c := range moves {
		next, _ := drop(b, c, p)
		score := -search(next, -p, depth-1, -beta, -alpha)
		if score > best {
			best = score
		}
		if score > alpha {
			alpha = score
		}
		if alpha >= beta {
			break
		}
	}
	return best
}
func bestMove(b board, p int8, depth int) (int, int, error) {
	if depth < 1 || depth > 6 || (p != 1 && p != -1) {
		return 0, 0, fmt.Errorf("invalid depth or player")
	}
	if winner(b) != 0 || len(legal(b)) == 0 {
		return 0, 0, fmt.Errorf("finished position")
	}
	column, best := -1, -1000000
	for _, c := range legal(b) {
		next, _ := drop(b, c, p)
		score := -search(next, -p, depth-1, -1000000, -best)
		if score > best {
			column, best = c, score
		}
	}
	return column, best, nil
}
func loadMoves(text string) (board, int8, error) {
	var b board
	p := int8(1)
	if strings.TrimSpace(text) == "" {
		return b, p, nil
	}
	parts := strings.Split(text, ",")
	if len(parts) > 42 {
		return b, p, fmt.Errorf("at most 42 moves")
	}
	for _, part := range parts {
		if winner(b) != 0 {
			return b, p, fmt.Errorf("moves continue after a win")
		}
		c, err := strconv.Atoi(strings.TrimSpace(part))
		if err != nil {
			return b, p, err
		}
		b, err = drop(b, c-1, p)
		if err != nil {
			return b, p, err
		}
		p = -p
	}
	return b, p, nil
}
func label(p int8) string {
	if p == 1 {
		return "X"
	}
	if p == -1 {
		return "O"
	}
	return "none"
}
func main() {
	moves := flag.String("moves", "", "comma-separated columns 1..7; X starts")
	depth := flag.Int("depth", 5, "search depth, 1..6")
	flag.Parse()
	b, p, err := loadMoves(*moves)
	if err == nil && (flag.NArg() != 0 || *depth < 1 || *depth > 6) {
		err = fmt.Errorf("use depth 1..6 and no positional arguments")
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	rows := make([]string, 6)
	for r := range b {
		for _, v := range b[r] {
			if v == 0 {
				rows[r] += "."
			} else {
				rows[r] += label(v)
			}
		}
	}
	result := map[string]any{"board": rows, "to_move": label(p), "winner": label(winner(b)), "recommended_column": nil}
	if winner(b) == 0 && len(legal(b)) > 0 {
		c, score, _ := bestMove(b, p, *depth)
		result["recommended_column"], result["score"] = c+1, score
	}
	_ = json.NewEncoder(os.Stdout).Encode(result)
}
