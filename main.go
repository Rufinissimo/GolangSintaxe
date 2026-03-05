package main

import (
	"fmt"
	"time"
)

/*
func main() {
	a := "Hello, Go!"
	println(a)
	println("------------------")
}
*/

/*
func soma(x int, y int) (int, bool) {
	if x > 10 {
		return x + y, true
	}
	return x + y, false
}

func main() {
	resultado, status := soma(10, 20)
	{
		fmt.Printf("O resultado é %d e o booleano é %t,", resultado, status)
	}
}
*/

/*type Curso struct {
	Nome      string
	Descricao string
	Preco     float64
}

func main() {
	curso := Curso{
		Nome:      "Golang",
		Descricao: "Linguagem nativa da Google",
		Preco:     00.00,
	}
	fmt.Println(curso.RetornarInfos())
	//fmt.Printf("O nome do curso é %s (%s). Avaliado em R$ %.2f (gratuito).", curso.Nome, curso.Descricao, curso.Preco)
}

func (c Curso) RetornarInfos() string {
	return fmt.Sprintf("O nome do curso é %s (%s). Avaliado em R$ %.2f (gratuito).",
		c.Nome, c.Descricao, c.Preco)
}
*/

/*
func Counter() {
	for i := 10; i >= 0; i-- {
		fmt.Println(i)
		time.Sleep(time.Second)
	}
}

func main() {
	Counter()
}*/

func worker(workerID int, data chan int) {
	for x := range data {
		fmt.Printf("Worker %d received %d\n", workerID, x)
		time.Sleep(time.Second)
	}
}

func main() {
	channel := make(chan int)
	go worker(1, channel)

	for range 10 {
		channel <- 1
	}
}
