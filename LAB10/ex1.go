package main

import (
	"fmt"
	"math/rand"
)

type Message struct {
	SenderID int
}

type Node struct {
	id       int
	infectat bool
	inbox    chan Message
}

func pushRunda(nod Node, noduri []Node, vecini [][]int, done chan bool) {
	if nod.infectat {
		j := rand.Intn(len(vecini[nod.id])) //foarte important: presupunem ca graful nu are noduri izolate, deci fiecare nod are cel putin un vecin
		destinatar := vecini[nod.id][j]
		mesaj := Message{
			SenderID: nod.id,
		}
		noduri[destinatar].inbox <- mesaj
	}
	done <- true
}
func primesteRunda(nod *Node) {
	for len(nod.inbox) > 0 {
		<-nod.inbox
		nod.infectat = true
	}
}
func main() {
	var n, m, s int
	fmt.Scan(&n, &m, &s)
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
	noduri := make([]Node, n)

	for i := 0; i < n; i++ {
		noduri[i].id = i
		if i == s {
			noduri[i].infectat = true
		}
		noduri[i].inbox = make(chan Message, n)
	}
	runde := 0
	mesajeTotale := 0
	nrInfectate := 1
	for nrInfectate < n {
		runde++
		mesajeTotale += nrInfectate
		done := make(chan bool)

		for i := range noduri {
			go pushRunda(noduri[i], noduri, vecini, done)
		}
		for i := 0; i < n; i++ {
			<-done
		}
		for i := range noduri {
			primesteRunda(&noduri[i])
		}
		nrInfectate = 0
		for i := range noduri {
			if noduri[i].infectat {
				nrInfectate++
			}
		}
	}
	fmt.Println(runde)
	fmt.Println(mesajeTotale)
}
