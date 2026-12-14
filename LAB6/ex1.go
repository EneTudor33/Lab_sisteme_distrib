package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"sort"
	"strconv"
	"strings"
	"time"
)

func diametru(adj [][]int) int {
	n := len(adj)
	diam := 0

	for src := 0; src < n; src++ {
		// BFS din nodul src
		dist := make([]int, n)

		for i := range dist {
			dist[i] = -1
		}

		dist[src] = 0
		queue := []int{src}

		for len(queue) > 0 {
			u := queue[0]
			queue = queue[1:]

			for _, v := range adj[u] {
				if dist[v] == -1 {
					dist[v] = dist[u] + 1
					queue = append(queue, v)
				}
			}
		}

		for _, d := range dist {
			if d == -1 {
				return -1
			}
			if d > diam {
				diam = d
			}
		}
	}

	return diam
}

type Info struct {
	ID    int
	Value int
}

type Memory map[Info]struct{}

type Node struct {
	ID        int
	Neighbors []int
	M         Memory
}

type Mesaj struct {
	From   int
	Memory Memory
}

func node(nod Node, canale []chan Mesaj, active []bool, done chan<- int) {
	for _, vecin := range nod.Neighbors {
		if active[vecin] {
			canale[vecin] <- Mesaj{
				From:   nod.ID,
				Memory: nod.M,
			}
		}
	}
	done <- nod.ID
}

func primeste(nod Node, canal <-chan Mesaj, nrMesaje int, done chan<- Node) {

	memorieNoua := make(Memory)

	for info := range nod.M {
		memorieNoua[info] = struct{}{}
	}

	for i := 0; i < nrMesaje; i++ {
		mesaj := <-canal
		for info := range mesaj.Memory {
			memorieNoua[info] = struct{}{}
		}
	}
	nod.M = memorieNoua

	done <- nod
}

func main() {
	scanner := bufio.NewScanner(os.Stdin)

	scanner.Scan()
	primaLinie := strings.Fields(scanner.Text())

	n, _ := strconv.Atoi(primaLinie[0])
	s, _ := strconv.Atoi(primaLinie[1])

	noduri := make([]Node, n)

	scanner.Scan()
	tokenuri := strings.Fields(scanner.Text())

	for i := range noduri {
		token, _ := strconv.Atoi(tokenuri[i])

		noduri[i].ID = i
		noduri[i].M = make(Memory)
		noduri[i].M[Info{i, token}] = struct{}{}
	}

	for i := range noduri {
		scanner.Scan()
		linie := strings.Fields(scanner.Text())

		if n <= 10 && len(linie) == 1 {
			linie = strings.Split(linie[0], "")
		}

		for _, valoare := range linie {
			vecin, err := strconv.Atoi(valoare)

			if err != nil || vecin < 0 || vecin >= n {
				fmt.Println("Vecin invalid:", valoare)
				return
			}

			noduri[i].Neighbors = append(noduri[i].Neighbors, vecin)
		}
	}

	adj := make([][]int, n)

	for i := range noduri {
		adj[i] = noduri[i].Neighbors
	}

	fmt.Println("n =", n, "s =", s)

	for _, nod := range noduri {
		fmt.Println("Nod:", nod.ID,
			"Vecini:", nod.Neighbors,
			"Memorie:", nod.M)
	}

	diam := diametru(adj)
	fmt.Println("Diametrul grafului:", diam)

	if diam == -1 {
		fmt.Println("Graful nu este tare conex!")
		return
	}

	canale := make([]chan Mesaj, n)

	for i := 0; i < n; i++ {
		canale[i] = make(chan Mesaj, n)
	}

	done := make(chan int, n)
	donePrimire := make(chan Node, n)

	active := make([]bool, n)

	for i := range active {
		active[i] = true
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	nrCrash := 0

	limita := (s + 1) * diam
	iteratieFinala := 0

	for t := 0; ; t++ {

		if nrCrash < s && rng.Intn(4) == 0 {
			var candidati []int

			for i := range active {
				if active[i] {
					candidati = append(candidati, i)
				}
			}

			if len(candidati) > 1 {
				ales := candidati[rng.Intn(len(candidati))]
				active[ales] = false
				nrCrash++

				fmt.Println("Crash nod", ales, "la iteratia", t)
			}
		}

		nrActive := 0

		for _, a := range active {
			if a {
				nrActive++
			}
		}

		for i := range noduri {
			if active[i] {
				go node(noduri[i], canale, active, done)
			}
		}

		for i := 0; i < nrActive; i++ {
			<-done
		}

		for i := range noduri {
			if !active[i] {
				continue
			}

			nrMesaje := 0

			for j := range noduri {
				if !active[j] {
					continue
				}

				for _, vecin := range noduri[j].Neighbors {
					if vecin == i {
						nrMesaje++
					}
				}
			}

			go primeste(noduri[i], canale[i], nrMesaje, donePrimire)
		}

		for i := 0; i < nrActive; i++ {
			nod := <-donePrimire
			noduri[nod.ID] = nod
		}

		iteratieFinala = t

		if t > limita {
			break
		}
	}

	fmt.Println("Iteratia de oprire:", iteratieFinala)
	fmt.Println("Numar crash-uri:", nrCrash)

	for i := range noduri {
		if !active[i] {
			continue
		}

		var informatii []Info

		for info := range noduri[i].M {
			informatii = append(informatii, info)
		}

		sort.Slice(informatii, func(a, b int) bool {
			return informatii[a].ID < informatii[b].ID
		})

		fmt.Println("Memoria finala a nodului", i, ":")

		for _, info := range informatii {
			fmt.Printf("(%d, %d) ", info.ID, info.Value)
		}

		fmt.Println()
		break
	}
}
