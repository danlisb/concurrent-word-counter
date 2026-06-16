package main

import (
	"sort"
	"strings"
	"sync"
	"unicode"
	"unicode/utf8"
)

// minWordLen é o tamanho mínimo, em caracteres (runas), que uma palavra
// precisa ter para ser contabilizada. Palavras com menos de 3 caracteres
// são ignoradas, conforme o enunciado.
const minWordLen = 3

// normalize transforma um trecho de texto na lista de palavras já tratadas:
//   - tudo é convertido para minúsculas;
//   - a pontuação é removida: qualquer caractere que não seja letra atua como
//     separador, então vírgulas, pontos, aspas, travessões, dígitos etc. somem;
//   - palavras com menos de minWordLen caracteres são descartadas.
//
// Esta é a ÚNICA função de tokenização do programa. As duas versões
// (sequencial e concorrente) a utilizam, de modo que qualquer diferença entre
// os mapas só pode vir da lógica de divisão/combinação concorrente — nunca de
// regras de limpeza divergentes.
func normalize(text string) []string {
	lower := strings.ToLower(text)
	tokens := strings.FieldsFunc(lower, func(r rune) bool {
		return !unicode.IsLetter(r)
	})

	words := make([]string, 0, len(tokens))
	for _, w := range tokens {
		if utf8.RuneCountInString(w) >= minWordLen {
			words = append(words, w)
		}
	}
	return words
}

// countWords conta a frequência das palavras de um trecho de texto, devolvendo
// um mapa palavra -> número de ocorrências. É o núcleo de contagem usado tanto
// pela versão sequencial quanto por cada worker da versão concorrente.
func countWords(text string) map[string]int {
	freq := make(map[string]int)
	for _, w := range normalize(text) {
		freq[w]++
	}
	return freq
}

// SequentialCount conta as palavras de todo o conteúdo de uma só vez, sem
// nenhum recurso de concorrência. Serve de referência para validar a versão
// concorrente.
func SequentialCount(data []byte) map[string]int {
	return countWords(string(data))
}

// ConcurrentCount conta as palavras explorando concorrência. O conteúdo é
// dividido em `workers` pedaços (sempre em fronteiras de espaço em branco);
// cada goroutine conta o seu pedaço em um mapa local e envia o resultado por um
// canal; a goroutine principal soma todos os mapas parciais em um único mapa
// final (padrão fan-out / fan-in).
func ConcurrentCount(data []byte, workers int) map[string]int {
	if workers < 1 {
		workers = 1
	}
	chunks := splitOnWhitespace(data, workers)

	// Canal com buffer do tamanho exato do número de pedaços: cada goroutine
	// envia exatamente um mapa parcial e nunca fica bloqueada no envio.
	partials := make(chan map[string]int, len(chunks))

	var wg sync.WaitGroup
	for _, chunk := range chunks {
		wg.Add(1)
		go func(c []byte) {
			defer wg.Done()
			partials <- countWords(string(c))
		}(chunk)
	}

	// Fecha o canal assim que todos os workers terminarem, para que o range
	// abaixo saiba quando parar.
	go func() {
		wg.Wait()
		close(partials)
	}()

	// Fan-in: combina os mapas parciais somando as frequências.
	final := make(map[string]int)
	for partial := range partials {
		for word, count := range partial {
			final[word] += count
		}
	}
	return final
}

// splitOnWhitespace divide data em (no máximo) n pedaços aproximadamente
// iguais, garantindo que cada corte caia sobre um espaço em branco. Assim,
// nenhuma palavra é partida entre dois pedaços — condição essencial para que a
// soma das contagens parciais seja idêntica à contagem sequencial.
//
// Cortar sempre num byte de espaço ASCII também é seguro para UTF-8: bytes de
// continuação de runas multibyte são sempre >= 0x80, então um espaço (0x20,
// 0x0a, ...) é necessariamente uma fronteira válida de runa.
func splitOnWhitespace(data []byte, n int) [][]byte {
	if n < 1 {
		n = 1
	}
	if len(data) == 0 || n == 1 {
		return [][]byte{data}
	}

	chunks := make([][]byte, 0, n)
	start := 0
	approx := len(data) / n
	for i := 1; i < n; i++ {
		end := start + approx
		if end >= len(data) {
			break
		}
		// Avança até o próximo espaço em branco para não cortar uma palavra.
		for end < len(data) && !isASCIISpace(data[end]) {
			end++
		}
		// Inclui o espaço encontrado no fim do pedaço da esquerda, de modo que
		// cada pedaço termine numa fronteira de separador.
		if end < len(data) {
			end++
		}
		chunks = append(chunks, data[start:end])
		start = end
	}
	chunks = append(chunks, data[start:]) // o último pedaço leva o restante
	return chunks
}

// isASCIISpace informa se o byte é um espaço em branco ASCII.
func isASCIISpace(b byte) bool {
	switch b {
	case ' ', '\t', '\n', '\r', '\v', '\f':
		return true
	default:
		return false
	}
}

// EqualMaps verifica se dois mapas de frequência são exatamente iguais: as
// mesmas palavras e a mesma frequência para cada palavra. Compara o mapa
// completo, não apenas as palavras mais frequentes.
func EqualMaps(a, b map[string]int) bool {
	if len(a) != len(b) {
		return false
	}
	for word, countA := range a {
		if countB, ok := b[word]; !ok || countA != countB {
			return false
		}
	}
	return true
}

// totalWords soma todas as frequências, devolvendo o total de palavras
// contabilizadas (após a filtragem).
func totalWords(freq map[string]int) int {
	total := 0
	for _, c := range freq {
		total += c
	}
	return total
}

// wordCount é um par palavra/frequência usado para ordenar o ranking.
type wordCount struct {
	Word  string
	Count int
}

// topWords devolve as n palavras mais frequentes, ordenadas por frequência
// decrescente. Em caso de empate, ordena alfabeticamente, de modo que a saída
// seja determinística.
func topWords(freq map[string]int, n int) []wordCount {
	list := make([]wordCount, 0, len(freq))
	for w, c := range freq {
		list = append(list, wordCount{Word: w, Count: c})
	}
	sort.Slice(list, func(i, j int) bool {
		if list[i].Count != list[j].Count {
			return list[i].Count > list[j].Count
		}
		return list[i].Word < list[j].Word
	})
	if n > len(list) {
		n = len(list)
	}
	return list[:n]
}
