package algos

import (
	"sync"
)

type Vertex struct {
	ID  int
	Val interface{}
}
type Edge struct {
	From   *Vertex
	To     *Vertex
	Weight float64
}
type Graph struct {
	Vertices map[int]*Vertex
	Edges    map[int][]*Edge
	Directed bool
}

func NewGraph(directed bool) *Graph {
	return &Graph{
		Vertices: make(map[int]*Vertex),
		Edges:    make(map[int][]*Edge),
		Directed: directed,
	}
}
func (g *Graph) AddVertex(id int, val interface{}) *Vertex {
	v := &Vertex{ID: id, Val: val}
	g.Vertices[id] = v
	g.Edges[id] = make([]*Edge, 0)
	return v
}
func (g *Graph) AddEdge(fromID, toID int, weight float64) {
	from, ok1 := g.Vertices[fromID]
	to, ok2 := g.Vertices[toID]

	if !ok1 || !ok2 {
		return
	}
	edge := &Edge{From: from, To: to, Weight: weight}
	g.Edges[fromID] = append(g.Edges[fromID], edge)

	if !g.Directed {
		reverseEdge := &Edge{From: from, To: to, Weight: weight}
		g.Edges[toID] = append(g.Edges[toID], reverseEdge)
	}
}
func (g *Graph) BFS(startID, targetID int) ([]int, int) {
	// проверяем существуют ли вершины
	if _, exists := g.Vertices[startID]; !exists {
		return nil, -1
	}
	if _, exists := g.Vertices[targetID]; !exists {
		return nil, -1
	}
	// начало = целевой точке
	if startID == targetID {
		return []int{startID}, 0
	}
	//вершина -> расстояние
	distances := &sync.Map{}
	distances.Store(startID, 0)
	//вершина -> родитель
	parents := &sync.Map{}

	queue := make(chan int, 10000)
	// посещенные вершины
	visited := &sync.Map{}
	visited.Store(startID, true)

	// нашли или нет
	found := false

	var foundMu sync.RWMutex
	var wg sync.WaitGroup

	for i := 0; i < 4; i++ {
		// создаем 4 воркера
		wg.Add(1)
		go func(workerId int) {
			defer wg.Done()

			for VertexID := range queue {
				foundMu.RLock()
				if found {
					foundMu.RUnlock()
					continue
				}
				foundMu.RUnlock()
				// получаем вершину из очереди
				distVal, _ := distances.Load(VertexID)
				currDist := distVal.(int)
				//получаем соседей
				neighbors := g.getNeighbors(VertexID)
				//обработка соседей
				for _, neighborId := range neighbors {
					if _, loaded := visited.LoadOrStore(neighborId, true); !loaded {
						distances.Store(neighborId, currDist+1)
						parents.Store(neighborId, VertexID)
						//проверка на нахождение
						if neighborId == targetID {
							foundMu.Lock()
							found = true
							foundMu.Unlock()
							return
						}
						queue <- neighborId
					}
				}
			}
		}(i)
	}
	queue <- startID

	go func() {
		wg.Wait()
		close(queue)
	}()
	for range queue {
		foundMu.RLock()
		if found == true {
			foundMu.RUnlock()
			break
		}
		foundMu.RUnlock()
	}
	if found == true {
		//восстановление пути
		distVal, _ := distances.Load(targetID)
		distance := distVal.(int)

		path := g.reconstructPath(parents, startID, targetID)
		return path, distance
	}
	return nil, -1
}
func (g *Graph) getNeighbors(VertexID int) []int {
	neighbors := []int{}

	if edges, exists := g.Edges[VertexID]; exists {
		for _, edge := range edges {
			neighbors = append(neighbors, edge.To.ID)
		}
	}
	return neighbors
}
func (g *Graph) reconstructPath(parents *sync.Map, startID, targetID int) []int {
	path := []int{targetID}
	current := targetID

	for current != startID {
		parentVal, ok := parents.Load(current)

		if !ok {
			return nil
		}
		parent := parentVal.(int)

		path = append([]int{parent}, path...)
		current = parent
	}
	return path
}
