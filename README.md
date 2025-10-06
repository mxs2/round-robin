
# Round Robin Scheduler

Um simulador de escalonamento de processos implementado em Go que demonstra algoritmos de **Round Robin** e **Priority Queue**.

## Funcionalidades

- **Priority Queue**: Implementação de fila de prioridade usando heap para processos com diferentes níveis de prioridade
- **Round Robin**: Simulação do algoritmo de escalonamento Round Robin com quantum configurável
- **Queue Circular**: Implementação eficiente de fila usando slice circular com redimensionamento automático

## Estruturas Implementadas

### Item (Priority Queue)
Representa um processo na fila de prioridade com valor, prioridade e índice.

### PriorityQueue
Implementa `heap.Interface` para manter processos ordenados por prioridade.

### Queue
Fila circular eficiente para o algoritmo Round Robin com capacidade dinâmica.

## Como Usar

```bash
go run main.go
```

O programa executa:
1. Demonstração da Priority Queue com 15 itens (5 alta, 5 média, 5 baixa prioridade)
2. Simulação de Round Robin com 3 processos e quantum = 2

## Outputs

Os resultados da execução são salvos em `outputs/output.txt`, contendo:
- Lista de processos ordenados por prioridade
- Log detalhado da execução do algoritmo Round Robin
- Tempo de execução e estatísticas dos processos

## Exemplo de Saída

```
Items em ordem de prioridade:
urgent1 (prioridade 10)
urgent2 (prioridade 10)
...

Simulação de Round Robin:
P1 executou 2 unidades (restam 3)
P2 executou 2 unidades (restam 5)
...
```
