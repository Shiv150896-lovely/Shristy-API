package Utils

func CheckWinner(board [9]string) (winner string, finished bool) {
	wins := [8][3]int{
		{0, 1, 2}, {3, 4, 5}, {6, 7, 8},
		{0, 3, 6}, {1, 4, 7}, {2, 5, 8},
		{0, 4, 8}, {2, 4, 6},
	}

	for _, w := range wins {
		a, b, c := w[0], w[1], w[2]
		if board[a] != "" && board[a] == board[b] && board[a] == board[c] {
			return board[a], true
		}
	}

	for _, s := range board {
		if s == "" {
			return "", false
		}
	}
	return "draw", true
}

func BoardStringToArray(s string) [9]string {
	var arr [9]string
	for i := 0; i < 9 && i < len(s); i++ {
		if s[i] == 'X' {
			arr[i] = "X"
		} else if s[i] == 'O' {
			arr[i] = "O"
		} else {
			arr[i] = ""
		}
	}
	return arr
}

func BoardArrayToString(arr [9]string) string {
	b := make([]byte, 9)
	for i := 0; i < 9; i++ {
		if arr[i] == "X" {
			b[i] = 'X'
		} else if arr[i] == "O" {
			b[i] = 'O'
		} else {
			b[i] = '-'
		}
	}
	return string(b)
}
