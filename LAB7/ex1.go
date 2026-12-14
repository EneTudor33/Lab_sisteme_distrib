package main

import (
	"fmt"
	"math/rand"
)

type Message struct {
	SenderID int
	Round    int
	Value    int
}

type Node struct {
	id          int
	x           int
	s           int
	n           int
	isByzantine bool
	inbox       chan Message
}
type Rezultat struct {
	id       int
	majority int
	mult     int
}

func broadcastRunda1(nod Node, noduri []Node, done chan bool) {
	for i := range noduri {
		valoare := nod.x
		if nod.isByzantine {
			valoare = rand.Intn(2)
		}
		mesaj := Message{
			SenderID: nod.id,
			Round:    1,
			Value:    valoare,
		}
		noduri[i].inbox <- mesaj
	}
	done <- true
}

func primesteRunda1(nod Node, rezultate chan Rezultat) {
	voturi0 := 0
	voturi1 := 0
	for i := 0; i < nod.n; i++ {
		mesaj := <-nod.inbox
		if mesaj.Value == 0 {
			voturi0++
		} else {
			voturi1++
		}
	}
	majority := 0
	mult := voturi0
	if voturi1 > voturi0 {
		majority = 1
		mult = voturi1
	}
	rezultate <- Rezultat{
		id:       nod.id,
		majority: majority,
		mult:     mult,
	}
}

func broadcastRunda2(king Node, majority int, noduri []Node, done chan bool) {
	for i := range noduri {
		valoare := majority
		if king.isByzantine {
			valoare = rand.Intn(2)
		}
		mesaj := Message{
			SenderID: king.id,
			Round:    2,
			Value:    valoare,
		}
		noduri[i].inbox <- mesaj
	}
	done <- true
}

func primesteRunda2(nod Node) int {
	mesaj := <-nod.inbox
	return mesaj.Value
}

func main() {
	var n, s int

	fmt.Scan(&n, &s)

	if n <= 4*s || s < 0 {
		fmt.Println("Conditia nu este respectata")
		return
	}

	noduri := make([]Node, n)

	for i := range noduri {
		var valoare int
		fmt.Scan(&valoare)
		noduri[i].id = i
		noduri[i].x = valoare
		noduri[i].n = n
		noduri[i].s = s
		noduri[i].isByzantine = false
		noduri[i].inbox = make(chan Message, n)
	}
	perm := rand.Perm(n)
	for i := 0; i < s; i++ {
		id := perm[i]
		noduri[id].isByzantine = true
	}
	fmt.Println("n =", n, "s =", s)
	for _, nod := range noduri {
		fmt.Println("Nod:", nod.id,
			"Valoare:", nod.x,
			"Bizantin:", nod.isByzantine)
	}

	for t := 0; t < s+2; t++ {
		fmt.Println("Faza:", t)

		done := make(chan bool)
		for i := range noduri {
			go broadcastRunda1(noduri[i], noduri, done)
		}

		for i := 0; i < n; i++ {
			<-done
		}

		rezultate := make(chan Rezultat, n)

		for i := range noduri {
			go primesteRunda1(noduri[i], rezultate)
		}

		majoritati := make([]int, n)
		multiplicitati := make([]int, n)

		for i := 0; i < n; i++ {
			rezultat := <-rezultate

			majoritati[rezultat.id] = rezultat.majority
			multiplicitati[rezultat.id] = rezultat.mult
		}

		king := noduri[t]
		doneRunda2 := make(chan bool)

		go broadcastRunda2(king, majoritati[t], noduri, doneRunda2)

		<-doneRunda2

		tie := make([]int, n)

		for i := range noduri {
			tie[i] = primesteRunda2(noduri[i])
		}

		for i := range noduri {
			if noduri[i].isByzantine {
				continue
			}
			if 2*multiplicitati[i] > n+2*s {
				noduri[i].x = majoritati[i]
			} else {
				noduri[i].x = tie[i]
			}
		}

		for i := range noduri {
			fmt.Println("Nodul", i, "x =", noduri[i].x)
		}
	}

	fmt.Println("Valori finale ale nodurilor corecte:")
	for i := range noduri {
		if !noduri[i].isByzantine {
			fmt.Println("Nodul", i, ":", noduri[i].x)
		}
	}
}
