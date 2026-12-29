package plush

type exitBlockStatment interface {
	exitBlock()
}

type returnObject struct {
	exitBlockStatment
	Value []any
}

type continueObject struct {
	exitBlockStatment
	Value []any
}

type breakObject struct {
	exitBlockStatment
	Value []any
}
