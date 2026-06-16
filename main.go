// Comando conta-palavras: lê um arquivo texto e conta a frequência de cada
// palavra de duas formas — sequencial e concorrente — comparando os resultados
// e medindo o tempo de cada versão.
//
// Uso:
//
//	go run . <arquivo.txt> [num_workers]
//
// O segundo argumento (opcional) define o número de workers/goroutines da
// versão concorrente. Quando omitido, usa o número de CPUs disponíveis.
package main

import (
	"fmt"
	"os"
	"runtime"
	"strconv"
	"time"
)

func main() {
	if len(os.Args) < 2 {
		fmt.Fprintf(os.Stderr, "uso: %s <arquivo.txt> [num_workers]\n", os.Args[0])
		os.Exit(1)
	}
	path := os.Args[1]

	// Por padrão usamos uma goroutine por CPU disponível; o usuário pode
	// sobrescrever esse valor pelo segundo argumento.
	workers := runtime.NumCPU()
	if len(os.Args) >= 3 {
		n, err := strconv.Atoi(os.Args[2])
		if err != nil || n < 1 {
			fmt.Fprintf(os.Stderr, "número de workers inválido: %q (use um inteiro >= 1)\n", os.Args[2])
			os.Exit(1)
		}
		workers = n
	}

	// A leitura do arquivo é feita uma única vez, FORA dos trechos medidos, de
	// modo que o tempo das duas versões reflita apenas o trabalho de contagem
	// sobre o mesmo conteúdo em memória — uma comparação justa e equivalente.
	data, err := os.ReadFile(path)
	if err != nil {
		fmt.Fprintf(os.Stderr, "erro ao ler o arquivo %q: %v\n", path, err)
		os.Exit(1)
	}

	// --- versão sequencial (trecho medido) ---
	startSeq := time.Now()
	seqFreq := SequentialCount(data)
	seqDuration := time.Since(startSeq)

	// --- versão concorrente (trecho medido) ---
	startConc := time.Now()
	concFreq := ConcurrentCount(data, workers)
	concDuration := time.Since(startConc)

	// --- comparação de corretude (mapa completo) ---
	equal := EqualMaps(seqFreq, concFreq)

	// --- saída ---
	fmt.Printf("Arquivo: %s\n", path)
	fmt.Printf("Workers (goroutines) na versão concorrente: %d\n", workers)
	fmt.Printf("Palavras distintas: %d\n", len(seqFreq))
	fmt.Printf("Total de palavras contadas: %d\n", totalWords(seqFreq))
	fmt.Println()
	fmt.Printf("Tempo sequencial:  %v\n", seqDuration)
	fmt.Printf("Tempo concorrente: %v\n", concDuration)
	fmt.Printf("Speedup (sequencial/concorrente): %s\n", speedup(seqDuration, concDuration))
	fmt.Printf("Resultados iguais: %s\n", simNao(equal))
	fmt.Println()
	fmt.Println("Top 20 palavras:")
	for i, wc := range topWords(seqFreq, 20) {
		fmt.Printf("%2d. %-15s %d\n", i+1, wc.Word, wc.Count)
	}
}

// simNao converte um booleano na resposta textual exigida pelo enunciado.
func simNao(b bool) string {
	if b {
		return "sim"
	}
	return "não"
}

// speedup formata a razão entre os tempos sequencial e concorrente, evitando
// divisão por zero em entradas muito pequenas.
func speedup(seq, conc time.Duration) string {
	if conc <= 0 {
		return "n/d"
	}
	return fmt.Sprintf("%.2fx", float64(seq)/float64(conc))
}
