package grid

// Dir is one of the four compass directions on a grid. Up is toward smaller y.
type Dir byte

const (
	Up    Dir = 'U'
	Down  Dir = 'D'
	Left  Dir = 'L'
	Right Dir = 'R'
)

// Dirs lists the four directions.
var Dirs = [4]Dir{Up, Down, Left, Right}

// Opposite returns the reverse direction.
func (d Dir) Opposite() Dir {
	switch d {
	case Up:
		return Down
	case Down:
		return Up
	case Left:
		return Right
	case Right:
		return Left
	}
	panic("grid: invalid direction " + string(rune(d)))
}

// Delta returns the (dx, dy) change for one step in this direction.
func (d Dir) Delta() (dx, dy int) {
	switch d {
	case Up:
		return 0, -1
	case Down:
		return 0, 1
	case Left:
		return -1, 0
	case Right:
		return 1, 0
	}
	panic("grid: invalid direction " + string(rune(d)))
}

// Move returns the position one step from (x, y) in this direction.
func (d Dir) Move(x, y int) (int, int) {
	dx, dy := d.Delta()
	return x + dx, y + dy
}
