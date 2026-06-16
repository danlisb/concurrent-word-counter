# Relatório de Uso de IA

Este documento registra o uso de ferramenta de IA na resolução da atividade
"Conta-palavras Concorrente em Go", conforme solicitado.

## Ferramenta, ambiente e versão

| Item | Descrição |
|------|-----------|
| **Ferramenta de IA** | Claude Code — CLI oficial da Anthropic para assistência de programação |
| **Modelo** | Claude Opus 4.8 (`claude-opus-4-8`) |
| **Forma de uso** | Interativa, via terminal, com a IA executando comandos (build, testes, execução) e editando arquivos no diretório do projeto |
| **Sistema operacional** | macOS 12.7.6 (Darwin 21.6.0) |
| **Processador** | Intel Core i7-4770HQ — 4 núcleos físicos / 8 lógicos |
| **Linguagem / toolchain** | Go 1.26.2 (`darwin/amd64`) |
| **Shell** | zsh |
| **Data** | 16/06/2026 |

## Passos vencidos

1. **Entendimento do problema.** Foi fornecida à IA a descrição completa da
   atividade. A IA confirmou os requisitos e definiu a estratégia concorrente
   (a definição da estratégia era livre): map-reduce no modelo *fan-out /
   fan-in* com goroutines e canais.

2. **Preparação do ambiente.** Verificação da instalação do Go, inicialização do
   módulo (`go mod init`) e download do dataset indicado no enunciado
   (A Christmas Carol, de Charles Dickens).

3. **Implementação.** Escrita do código em Go, separando responsabilidades:
   - `wordcount.go`: tokenização única compartilhada (`normalize`), versão
     sequencial (`SequentialCount`), versão concorrente (`ConcurrentCount`),
     divisão do texto em fronteiras de espaço (`splitOnWhitespace`), comparação
     de mapas (`EqualMaps`) e ranking das palavras (`topWords`);
   - `main.go`: leitura de argumentos, leitura do arquivo, medição de tempo das
     duas versões, comparação e impressão da saída.

   Decisão de projeto central: as duas versões usam **a mesma** função de
   tokenização, garantindo que a única diferença possível entre os mapas venha
   da lógica concorrente.

4. **Testes automatizados.** Escrita de `wordcount_test.go`, incluindo um teste
   que compara as versões sequencial e concorrente para vários números de
   workers e um teste que garante que a divisão nunca corta uma palavra.

5. **Depuração.** O teste da função de divisão falhou nas primeiras execuções —
   não por erro de contagem (a igualdade entre as versões já passava), mas porque
   a *asserção do teste* sobre as fronteiras dos pedaços estava formulada de modo
   estrito demais. A asserção foi corrigida para verificar o invariante correto:
   em cada fronteira, ou o pedaço da esquerda termina em espaço, ou o da direita
   começa em espaço (nos dois casos nenhuma palavra é cortada).

6. **Verificação.** Execução de `gofmt`, `go vet`, `go build` e
   `go test -race ./...` (todos os testes passam, inclusive sob o detector de
   condições de corrida), seguida da execução do programa sobre o dataset real
   com diferentes números de workers, confirmando `Resultados iguais: sim`.

7. **Coleta de medições.** O binário foi executado várias vezes para registrar a
   faixa de tempos e o speedup observado, usados na análise do README.

8. **Documentação.** Escrita do `README.md` (com execução, estratégia, divisão do
   trabalho, combinação dos parciais, verificação de correção, medição de tempo,
   análise de desempenho e dificuldades) e deste relatório.

## Observações sobre o uso da IA

- Todo o código foi gerado e revisado de forma interativa: cada etapa foi
  compilada, testada e executada antes de prosseguir, com evidências reais de
  saída (e não suposições).
- As medições de tempo apresentadas no README vêm de execuções reais na máquina
  descrita acima; podem variar conforme o hardware e a carga do sistema.
