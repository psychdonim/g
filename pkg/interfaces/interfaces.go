package interfaces

type Server interface {
	Start() error
	Stop() error
	Hook(QueryEngine) error
}

type QueryEngine interface {
	Execute(string) error
	LastResult() string
	Hook(Storage)
}

type Compiler interface{}

type VirtualMachine interface {
}

type TableOperator interface {
	BeginTransaction() error
	EndTransaction() error
	CreateNode() error
	CreateEdge() error
	ReadNode() error
}

type Pager interface {
	ReadPage(number int) ([]byte, error)
	WritePage(number int, data []byte) error
	MakePage() (int, error)
}

type Storage interface {
	Create(*Node) error
	Connect(fromId, toId int, note *Note) error
	Read(id int) (*Node, error)
	Update(*Node) error
	Delete(id int) error

	// TODO : Дать доступ к внутренней структуре? Либо добавить метод для поиска по условиям внутрь storage
}
