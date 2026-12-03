module github.com/akhenakh/rp9ux/examples/tutorial

go 1.24

require (
	github.com/akhenakh/rp9ux v0.0.0
	tinygo.org/x/drivers v0.37.0
)

require github.com/google/shlex v0.0.0-20191202100458-e7afc7fbc510 // indirect

replace github.com/akhenakh/rp9ux => ../..
