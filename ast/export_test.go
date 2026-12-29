package ast

func FirstEnding(count int, at uint32, end func(i int) (uint32, bool)) (int, bool) {
	return firstEnding(count, at, end)
}
