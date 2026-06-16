package main

import (
	"reflect"
	"strings"
	"testing"
)

// TestNormalize garante as regras de limpeza: minúsculas, remoção de pontuação
// e descarte de palavras com menos de 3 caracteres.
func TestNormalize(t *testing.T) {
	in := "The, QUICK brown fox; a an it... Brown!! IT's"
	got := normalize(in)
	want := []string{"the", "quick", "brown", "fox", "brown"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("normalize() = %v, esperado %v", got, want)
	}
}

// TestSequentialCount confere as frequências de um texto pequeno conhecido.
func TestSequentialCount(t *testing.T) {
	freq := SequentialCount([]byte("The cat, the dog and THE cat!"))
	want := map[string]int{"the": 3, "cat": 2, "dog": 1, "and": 1}
	if !reflect.DeepEqual(freq, want) {
		t.Fatalf("SequentialCount() = %v, esperado %v", freq, want)
	}
}

// TestConcurrentMatchesSequential é o teste central de corretude: para vários
// números de workers, a versão concorrente deve produzir exatamente o mesmo
// mapa que a versão sequencial. É o que prova que a divisão em pedaços não
// parte palavras e que a combinação dos parciais está correta.
func TestConcurrentMatchesSequential(t *testing.T) {
	base := "the quick brown fox jumps over the lazy dog. Foo, bar; baz! qux? the the the.\n"
	data := []byte(strings.Repeat(base, 5000))
	seq := SequentialCount(data)

	for _, w := range []int{1, 2, 3, 4, 7, 16, 64, 1000, 100000} {
		conc := ConcurrentCount(data, w)
		if !EqualMaps(seq, conc) {
			t.Fatalf("workers=%d: mapa concorrente difere do sequencial", w)
		}
	}
}

// TestSplitChunkCount garante que a divisão nunca devolve mais do que N pedaços
// (proteção contra off-by-one / "N+1" na geração dos pedaços), inclusive quando
// N é maior que o tamanho do conteúdo.
func TestSplitChunkCount(t *testing.T) {
	data := []byte("alpha beta gamma delta epsilon zeta eta theta iota kappa")
	for _, n := range []int{1, 2, 3, 4, 5, 8, 10, 50, 1000} {
		chunks := splitOnWhitespace(data, n)
		if len(chunks) > n {
			t.Fatalf("n=%d: gerou %d pedaços (esperado no máximo %d)", n, len(chunks), n)
		}
		if len(chunks) == 0 {
			t.Fatalf("n=%d: nenhum pedaço gerado", n)
		}
	}
}

// TestEmptyInput garante que entrada vazia não quebra nenhuma das versões.
func TestEmptyInput(t *testing.T) {
	seq := SequentialCount(nil)
	conc := ConcurrentCount(nil, 8)
	if len(seq) != 0 || !EqualMaps(seq, conc) {
		t.Fatalf("entrada vazia deveria gerar mapas vazios e iguais")
	}
}

// TestEqualMaps cobre os casos de igualdade e diferença de mapas.
func TestEqualMaps(t *testing.T) {
	a := map[string]int{"foo": 1, "bar": 2}
	if !EqualMaps(a, map[string]int{"foo": 1, "bar": 2}) {
		t.Error("mapas idênticos deveriam ser iguais")
	}
	if EqualMaps(a, map[string]int{"foo": 1, "bar": 3}) {
		t.Error("frequência diferente deveria gerar desigualdade")
	}
	if EqualMaps(a, map[string]int{"foo": 1}) {
		t.Error("conjuntos de palavras diferentes deveriam gerar desigualdade")
	}
}

// TestSplitOnWhitespaceNoSplit confirma que nenhum corte cai no meio de uma
// palavra: a concatenação dos pedaços reproduz o texto original e cada
// fronteira é um espaço em branco.
func TestSplitOnWhitespaceNoSplit(t *testing.T) {
	data := []byte("alpha beta gamma delta epsilon zeta eta theta iota kappa")
	for _, n := range []int{1, 2, 3, 5, 8, 50} {
		chunks := splitOnWhitespace(data, n)

		var joined []byte
		for _, c := range chunks {
			joined = append(joined, c...)
		}
		if string(joined) != string(data) {
			t.Fatalf("n=%d: concatenação dos pedaços difere do original", n)
		}
		// Em cada fronteira, ou o pedaço da esquerda termina em espaço ou o da
		// direita começa em espaço: nos dois casos a fronteira cai sobre um
		// separador e nenhuma palavra é cortada ao meio.
		for i := 0; i < len(chunks)-1; i++ {
			left, right := chunks[i], chunks[i+1]
			if len(left) == 0 || len(right) == 0 {
				continue
			}
			if !isASCIISpace(left[len(left)-1]) && !isASCIISpace(right[0]) {
				t.Fatalf("n=%d: fronteira entre os pedaços %d e %d corta uma palavra", n, i, i+1)
			}
		}
	}
}
