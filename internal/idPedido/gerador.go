package gerador

import "fmt"

type gerador struct {
	ultimodId int
}

var instancia gerador

func Proximo() string {
	return instancia.proximo()
}

func (g *gerador) proximo() string {
	g.ultimodId++
	return fmt.Sprintf("PED-%d", g.ultimodId)
}

func (g *gerador) GerarId() int {
	g.ultimodId++
	return g.ultimodId
}

func (g *gerador) ProximoId() string {
	return fmt.Sprintf("PED-%d", g.GerarId())
}
