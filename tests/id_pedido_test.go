package tests

import (
	"fmt"
	"testing"

	gerador "rangoja/internal/idPedido"
)

func TestGeradorCompartilhaSequenciaEmChamadasConcorrentes(t *testing.T) {
	primeiro := gerador.Proximo()
	var inicio uint64
	if _, err := fmt.Sscanf(primeiro, "PED-%d", &inicio); err != nil || primeiro != fmt.Sprintf("PED-%06d", inicio) || inicio == 0 {
		t.Fatalf("ID fora do formato esperado: %q", primeiro)
	}

	const quantidade = 100
	ids := make(chan string, quantidade)
	for range quantidade {
		go func() { ids <- gerador.Proximo() }()
	}

	recebidos := make(map[string]bool, quantidade)
	for range quantidade {
		id := <-ids
		if recebidos[id] {
			t.Errorf("ID repetido: %q", id)
		}
		recebidos[id] = true
	}
	for numero := inicio + 1; numero <= inicio+quantidade; numero++ {
		esperado := fmt.Sprintf("PED-%06d", numero)
		if !recebidos[esperado] {
			t.Errorf("ID ausente: %q", esperado)
		}
	}
}
