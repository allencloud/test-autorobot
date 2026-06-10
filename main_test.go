package main

import "testing"

func TestSquare(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"正数", 5, 25},
		{"负数", -3, 9},
		{"零", 0, 0},
		{"一", 1, 1},
		{"负一", -1, 1},
		{"较大数", 1000, 1000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Square(tt.n); got != tt.want {
				t.Errorf("Square(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestCube(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"正数", 5, 125},
		{"负数", -3, -27},
		{"零", 0, 0},
		{"一", 1, 1},
		{"负一", -1, -1},
		{"较大数", 100, 1000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Cube(tt.n); got != tt.want {
				t.Errorf("Cube(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestQuartic(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"正数", 5, 625},
		{"负数", -3, 81},
		{"零", 0, 0},
		{"一", 1, 1},
		{"负一", -1, 1},
		{"较大数", 100, 100000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Quartic(tt.n); got != tt.want {
				t.Errorf("Quartic(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}

func TestQuintic(t *testing.T) {
	tests := []struct {
		name string
		n    int
		want int
	}{
		{"正数", 5, 3125},
		{"负数", -3, -243},
		{"零", 0, 0},
		{"一", 1, 1},
		{"负一", -1, -1},
		{"较大数", 100, 10000000000},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Quintic(tt.n); got != tt.want {
				t.Errorf("Quintic(%d) = %d, want %d", tt.n, got, tt.want)
			}
		})
	}
}
