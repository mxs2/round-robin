package main

import (
	"container/heap"
	"fmt"
	"maps"
)

// Item representa um item na fila de prioridade
type Item struct {
	value    string // O valor do item; neste caso, o nome do processo
	priority int    // A prioridade do item no heap
	index    int    // O índice do item na heap
}

// A PriorityQueue implementa heap.Interface e mantém os itens em ordem de prioridade.
type PriorityQueue []*Item

func (pq PriorityQueue) Len() int { return len(pq) }

func (pq PriorityQueue) Less(i, j int) bool {
	return pq[i].priority > pq[j].priority
}

func (pq PriorityQueue) Swap(i, j int) {
	pq[i], pq[j] = pq[j], pq[i]
	pq[i].index = i
	pq[j].index = j
}

func (pq *PriorityQueue) Push(x any) {
	n := len(*pq)
	item := x.(*Item)
	item.index = n
	*pq = append(*pq, item)
}

func (pq *PriorityQueue) Pop() any {
	old := *pq
	n := len(old)
	item := old[n-1]
	old[n-1] = nil
	item.index = -1 // para segurança
	*pq = old[0 : n-1]
	return item
}

// Queue implementa uma fila mais eficiente usando slice circular
type Queue struct {
	items []string
	head  int
	tail  int
	size  int
}

func NewQueue(capacity int) *Queue {
	return &Queue{
		items: make([]string, capacity),
		head:  0,
		tail:  0,
		size:  0,
	}
}

func (q *Queue) Enqueue(item string) {
	if q.size == len(q.items) {
		q.resize()
	}
	q.items[q.tail] = item
	q.tail = (q.tail + 1) % len(q.items)
	q.size++
}

func (q *Queue) Dequeue() string {
	if q.size == 0 {
		return ""
	}
	item := q.items[q.head]
	q.head = (q.head + 1) % len(q.items)
	q.size--
	return item
}

func (q *Queue) IsEmpty() bool {
	return q.size == 0
}

func (q *Queue) resize() {
	newItems := make([]string, len(q.items)*2)
	for i := 0; i < q.size; i++ {
		newItems[i] = q.items[(q.head+i)%len(q.items)]
	}
	q.items = newItems
	q.head = 0
	q.tail = q.size
}

// RoundRobin simula o algoritmo de escalonamento Round Robin
func RoundRobin(processes map[string]int, quantum int) {
	// Inicializa a fila eficiente com os processos do mapa
	queue := NewQueue(len(processes))
	for process := range processes {
		queue.Enqueue(process)
	}

	remaining := make(map[string]int)
	maps.Copy(remaining, processes)

	for !queue.IsEmpty() {
		process := queue.Dequeue()

		if remaining[process] > quantum {
			fmt.Printf("%s executou %d unidades (restam %d)\n", process, quantum, remaining[process]-quantum)
			remaining[process] -= quantum
			queue.Enqueue(process)
		} else if remaining[process] > 0 {
			fmt.Printf("%s executou %d unidades (restam 0)\n", process, remaining[process])
			remaining[process] = 0
		}
	}
}

func main() {
	// Exemplo de uso da Priority Queue com 15 itens (5 alta, 5 média, 5 baixa prioridade)
	items := map[string]int{
		// Alta prioridade (9-10)
		"urgent1": 10,
		"urgent2": 10,
		"urgent3": 9,
		"urgent4": 9,
		"urgent5": 10,
		// Média prioridade (5-6)
		"medium1": 5,
		"medium2": 6,
		"medium3": 5,
		"medium4": 6,
		"medium5": 5,
		// Baixa prioridade (1-2)
		"low1": 1,
		"low2": 2,
		"low3": 1,
		"low4": 2,
		"low5": 1,
	}

	pq := make(PriorityQueue, len(items))
	i := 0
	for value, priority := range items {
		pq[i] = &Item{
			value:    value,
			priority: priority,
			index:    i,
		}
		i++
	}
	heap.Init(&pq)

	fmt.Println("Items em ordem de prioridade:")
	for pq.Len() > 0 {
		item := heap.Pop(&pq).(*Item)
		fmt.Printf("%s (prioridade %d)\n", item.value, item.priority)
	}

	// Simulação de Round Robin
	processes := map[string]int{
		"P1": 5,
		"P2": 7,
		"P3": 3,
	}
	quantum := 2
	fmt.Println("\nSimulação de Round Robin:")
	RoundRobin(processes, quantum)
}
