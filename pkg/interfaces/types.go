package interfaces

type Node struct {
	Id    int
	Notes map[string]*Note
	In    []*Node
	Out   []*Node
}

type Note struct {
	Label string
	Items map[string]any
}

type PageOffset struct {
	Page   int
	Offset int16
}
