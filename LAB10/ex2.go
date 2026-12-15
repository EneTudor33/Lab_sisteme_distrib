package main

import (
	"fmt"
	"math"
	"math/rand"
)

type Node struct {
	id      int
	valoare float64
}

func main() {
	var n, m, k int
	fmt.Scan(&n, &m, &k)
	noduri := make([]Node, n)
	for i := 0; i < n; i++ {
		noduri[i].id = i
		fmt.Scan(&noduri[i].valoare)
	}
	vecini := make([][]int, n)
	for i := 0; i < m; i++ {
		var u, v int
		fmt.Scan(&u, &v)
		vecini[u] = append(vecini[u], v)
		vecini[v] = append(vecini[v], u)
	}
	for i := 0; i < n; i++ {
		fmt.Println(i, "are vecinii:", vecini[i])
	}
	for t := 0; t < k; t++ {
		i := rand.Intn(n)
		j := vecini[i][rand.Intn(len(vecini[i]))]
		medie := (noduri[i].valoare + noduri[j].valoare) / 2
		noduri[i].valoare = medie
		noduri[j].valoare = medie
	}
	consens := true
	for i := 1; i < n; i++ {
		if math.Abs(noduri[i].valoare-noduri[0].valoare) > 0.0001 {
			consens = false
			break
		}
	}
	if consens {
		fmt.Printf("Consens: %.4f\n", noduri[0].valoare)
	} else {
		for i := 0; i < n; i++ {
			if i > 0 {
				fmt.Print(" ")
			}
			fmt.Printf("%.4f", noduri[i].valoare)
		}
		fmt.Println()
	}
}
