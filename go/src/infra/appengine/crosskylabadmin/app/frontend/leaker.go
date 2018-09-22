package frontend

type Leaker interface {
	Echo(int) int
	NeverCall() error
}
