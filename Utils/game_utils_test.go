package Utils

import "testing"

func TestCheckWinner(t *testing.T) {
	tests := []struct {
		board    [9]string
		winner   string
		finished bool
	}{
		{[9]string{"X", "X", "X", "", "", "", "", "", ""}, "X", true},
		{[9]string{"", "", "", "O", "O", "O", "", "", ""}, "O", true},
		{[9]string{"X", "", "", "X", "", "", "X", "", ""}, "X", true},
		{[9]string{"X", "O", "X", "O", "X", "O", "O", "X", "O"}, "draw", true},
		{[9]string{"X", "", "", "", "", "", "", "", ""}, "", false},
	}

	for _, tt := range tests {
		w, f := CheckWinner(tt.board)
		if w != tt.winner || f != tt.finished {
			t.Errorf("CheckWinner(%v) = %v, %v; want %v, %v", tt.board, w, f, tt.winner, tt.finished)
		}
	}
}

func TestBoardConversions(t *testing.T) {
	board := [9]string{"X", "O", "", "X", "", "", "", "", ""}
	str := BoardArrayToString(board)
	arr := BoardStringToArray(str)
	if arr != board {
		t.Errorf("Board conversion failed: %v != %v", arr, board)
	}
}
