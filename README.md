# Conta-palavras Concorrente em Go

Programa em Go para contagem de frequência de palavras em um arquivo texto, em
duas versões — **sequencial** e **concorrente** — que produzem exatamente o
mesmo mapa de frequências. A versão sequencial serve de referência para validar
a correção da versão concorrente.

## Requisitos atendidos

A partir de um arquivo texto, o programa:

- recebe o caminho do arquivo como entrada;
- lê o conteúdo do arquivo;
- converte as palavras para minúsculas;
- remove pontuação simples;
- ignora palavras com menos de 3 caracteres;
- conta a frequência de cada palavra (mapa `map[string]int`);
- apresenta as 20 palavras mais frequentes;
- mede separadamente o tempo das versões sequencial e concorrente;
- compara o **mapa completo** das duas versões e informa se são iguais.

## Como executar

Pré-requisito: **Go 1.21+** (desenvolvido e testado com Go 1.26).

Baixe o dataset (já incluído neste repositório; o comando abaixo só é necessário
se quiser obtê-lo novamente):

```bash
curl -L -o AChristmasCarol_CharlesDickens_English.txt \
  https://raw.githubusercontent.com/FilipeLopesPires/LargeText-WordCount/main/datasets/AChristmasCarol_CharlesDickens/AChristmasCarol_CharlesDickens_English.txt
```

Execute:

```bash
# usa, por padrão, uma goroutine por CPU disponível
go run . AChristmasCarol_CharlesDickens_English.txt

# opcional: define o número de workers/goroutines da versão concorrente
go run . AChristmasCarol_CharlesDickens_English.txt 4
```

Saída de exemplo:

```
Arquivo: AChristmasCarol_CharlesDickens_English.txt
Workers (goroutines) na versão concorrente: 8
Palavras distintas: 4307
Total de palavras contadas: 23444

Tempo sequencial:  7.04ms
Tempo concorrente: 3.26ms
Speedup (sequencial/concorrente): 2.16x
Resultados iguais: sim

Top 20 palavras:
 1. the             1629
 2. and             1082
 3. was             435
 ...
```

### Testes

A correção é verificada automaticamente por testes (inclusive sob o detector de
condições de corrida do Go):

```bash
go test -race ./...
```

## Tratamento das palavras

A limpeza do texto está concentrada em uma **única** função, `normalize`
(em [`wordcount.go`](wordcount.go)), usada **tanto pela versão sequencial quanto
por cada worker da versão concorrente**. Isso é proposital: como as duas versões
compartilham exatamente as mesmas regras de tokenização, qualquer diferença
entre os mapas só poderia vir da lógica de divisão/combinação concorrente —
nunca de regras de limpeza divergentes.

Regras aplicadas:

1. **minúsculas** — todo o texto é convertido com `strings.ToLower`;
2. **remoção de pontuação** — qualquer caractere que não seja letra
   (`unicode.IsLetter`) é tratado como separador; assim vírgulas, pontos, aspas,
   travessões, dígitos etc. desaparecem;
3. **descarte de palavras curtas** — palavras com menos de 3 caracteres (runas)
   são ignoradas.

## Estratégia concorrente

A estratégia escolhida é um **map-reduce** clássico no modelo
**fan-out / fan-in** com goroutines e canais:

```
            arquivo em memória ([]byte)
                      │
        splitOnWhitespace(data, N)   ← divide em N pedaços
                      │
        ┌───────┬───────┬───────┐
        ▼       ▼       ▼       ▼
     worker  worker  worker  worker      ← N goroutines (fan-out)
   (mapa    (mapa   (mapa   (mapa        cada uma conta o seu pedaço
   parcial) parcial)parcial)parcial)        em um map[string]int local
        │       │       │       │
        └───────┴───┬───┴───────┘
                    ▼
              canal `partials`           ← fan-in
                    ▼
       goroutine principal soma os
       mapas parciais → mapa final
```

### Como o trabalho foi dividido

A função `splitOnWhitespace` divide o conteúdo (já em memória, como `[]byte`) em
`N` pedaços de tamanho aproximadamente igual, onde `N` é o número de workers.

O ponto crítico de correção é que **nenhuma palavra pode ser partida entre dois
pedaços** — caso contrário a soma das contagens parciais não bateria com a
contagem sequencial. Por isso, cada corte é deslocado para a frente até o próximo
**espaço em branco**, e esse espaço é incluído no fim do pedaço da esquerda.
Como toda palavra é uma sequência de letras, e o corte sempre cai sobre um
separador, nenhuma palavra é dividida.

Cortar num byte de espaço ASCII também é seguro para UTF-8: bytes de continuação
de runas multibyte são sempre `>= 0x80`, então um espaço (`0x20`, `0x0a`, ...) é
necessariamente uma fronteira válida de runa — não há risco de partir um caractere
acentuado ou um travessão ao meio.

Cada pedaço é processado por uma goroutine independente, que tokeniza e conta o
seu trecho em um `map[string]int` **local** — sem nenhuma estrutura compartilhada
entre as goroutines durante a contagem. Por isso não há necessidade de mutex no
trabalho pesado, e o programa passa limpo no detector de corrida (`go test -race`).

### Como os resultados parciais foram combinados

Cada worker envia o seu mapa parcial por um canal com buffer (`partials`). Uma
goroutine auxiliar fecha o canal assim que todos os workers terminam
(`sync.WaitGroup` + `close`). A goroutine principal então faz o **fan-in**:
percorre o canal e soma as frequências de cada mapa parcial em um único mapa
final:

```go
final := make(map[string]int)
for partial := range partials {
    for word, count := range partial {
        final[word] += count
    }
}
```

A combinação é feita por uma única goroutine, então o mapa final também é
escrito por um único dono — não há escrita concorrente no mesmo mapa.

## Como a correção foi verificada

São dois níveis de verificação:

1. **Em tempo de execução**, o próprio programa compara o **mapa completo** das
   duas versões com a função `EqualMaps`, que confere:
   - se os dois mapas têm a mesma quantidade de palavras;
   - se cada palavra existe nos dois mapas com a **mesma** frequência.

   O resultado é impresso como `Resultados iguais: sim/não`. A comparação cobre
   todo o mapa, não apenas as 20 palavras mais frequentes.

2. **Em testes automatizados** ([`wordcount_test.go`](wordcount_test.go)):
   - `TestConcurrentMatchesSequential` roda as duas versões sobre um texto grande
     com diversos números de workers (1, 2, 3, 4, 7, 16, 64, 1000, 100000) e
     exige que os mapas sejam idênticos em todos os casos;
   - `TestSplitOnWhitespaceNoSplit` garante que a divisão nunca corta uma palavra
     ao meio;
   - testes adicionais cobrem a tokenização, a contagem e os casos de borda
     (entrada vazia).

   Os testes também rodam sob `go test -race`, confirmando a ausência de
   condições de corrida.

## Como o tempo de execução foi medido

A medição usa `time.Now()` / `time.Since()` em torno **apenas do trabalho de
contagem**, de forma equivalente nas duas versões:

```go
startSeq := time.Now()
seqFreq := SequentialCount(data)
seqDuration := time.Since(startSeq)

startConc := time.Now()
concFreq := ConcurrentCount(data, workers)
concDuration := time.Since(startConc)
```

A **leitura do arquivo é feita uma única vez, fora dos dois trechos medidos**.
As duas versões recebem o mesmo conteúdo já em memória (`[]byte`), de modo que o
tempo medido reflete somente a contagem — uma comparação justa, sem incluir I/O
de disco em nenhum dos lados.

## Resultado: a versão concorrente foi mais rápida?

**Mais rápida**, na máquina de teste. Em execuções típicas sobre o dataset (A
Christmas Carol, ~163 KB, 23.444 palavras contabilizadas, 4.307 distintas):

| Versão      | Tempo típico | Speedup        |
|-------------|--------------|----------------|
| Sequencial  | ~6,6–7,1 ms  | 1,00x (base)   |
| Concorrente (8 workers) | ~3,3–4,0 ms | **~1,7–2,2x** |

Máquina de teste: Intel Core i7-4770HQ (4 núcleos físicos / 8 lógicos), macOS
12.7.6, Go 1.26.2.

Variando o número de workers (execução representativa na mesma máquina):

| Workers | Tempo concorrente | Speedup |
|---------|-------------------|---------|
| 1       | ~5,6 ms           | ~1,1x   |
| 4       | ~3,9 ms           | ~1,9x   |
| 8       | ~3,2 ms           | ~2,1x   |

A progressão confirma a análise: com **1 worker** o desempenho é praticamente o
do sequencial (o pequeno overhead extra vem da divisão e da combinação dos
parciais); o salto de **1 → 4** reflete o uso dos 4 núcleos físicos; e de
**4 → 8** o ganho adicional é menor, porque os 4 núcleos "lógicos" extras vêm de
Hyperthreading, não de núcleos físicos.

O ganho é real, mas **sub-linear** em relação ao número de núcleos. Os motivos:

- **A combinação (reduce) é sequencial.** Somar os mapas parciais é feito por uma
  única goroutine — é a parcela serial do programa (Lei de Amdahl). Quanto mais
  workers, mais mapas parciais para combinar.
- **O arquivo é pequeno.** Com ~163 KB, o tempo total é da ordem de milissegundos,
  então o custo fixo de criar goroutines, alocar mapas e somar parciais pesa
  proporcionalmente mais.
- **Hyperthreading.** São 4 núcleos físicos; os 8 "lógicos" não dobram a vazão de
  um trabalho intensivo em CPU/memória.

Para arquivos bem maiores, a tendência é o speedup se aproximar mais do número de
núcleos físicos, porque a fase paralela (contagem) domina o tempo total.

## Dificuldades encontradas

- **Divisão sem cortar palavras.** O maior cuidado de correção foi garantir que a
  divisão em pedaços não partisse uma palavra na fronteira (o que inflaria
  artificialmente a contagem de duas "meias-palavras" e quebraria a igualdade com
  a versão sequencial). A solução foi deslocar cada corte até o próximo espaço em
  branco.
- **Fronteiras de runa em UTF-8.** Cortar a fatia de bytes em qualquer posição
  poderia partir um caractere multibyte. Cortar sempre sobre um espaço ASCII
  resolve o problema, pois espaços nunca fazem parte de uma runa multibyte.
- **Determinismo da saída.** Mapas em Go não têm ordem de iteração definida; o
  ranking das 20 palavras é ordenado por frequência e, em caso de empate, por
  ordem alfabética, para que a saída seja sempre a mesma.
- **Medição justa.** Foi preciso garantir que a leitura do disco ficasse fora dos
  trechos cronometrados, para que a comparação medisse só o algoritmo de contagem.
- **Tempos pequenos e variáveis.** Como o dataset é pequeno, os tempos são da
  ordem de milissegundos e variam entre execuções; por isso a análise considera
  uma faixa de valores e várias execuções, não um único número.

## Estrutura do projeto

```
.
├── main.go              # entrada: argumentos, orquestração, medição de tempo e saída
├── wordcount.go         # tokenização, versões sequencial e concorrente, divisão, comparação e ranking
├── wordcount_test.go    # testes de correção (incl. concorrente == sequencial) e de borda
├── go.mod
├── README.md
├── RELATORIO-IA.md      # relatório de uso de IA
└── AChristmasCarol_CharlesDickens_English.txt   # dataset
```
