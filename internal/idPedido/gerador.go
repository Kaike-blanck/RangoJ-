package gerador

import (
	"fmt"
	"sync"
)

type gerador struct {
	mu       sync.Mutex
	ultimoID uint64
}

var instancia gerador

func Proximo() string {
	return instancia.proximo()
}

func (g *gerador) proximo() string {
	g.mu.Lock()
	g.ultimoID++
	id := g.ultimoID
	g.mu.Unlock()

	return fmt.Sprintf("PED-%06d", id)
}
