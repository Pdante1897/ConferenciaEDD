package main

import (
	"conferenciaEDD/blockchain"
	"fmt"
)

func main() {
	// Dificultad baja para pruebas locales (aumenta para mayor coste de minado)
	bc := blockchain.NewBlockchain(5)

	// añadir algunos bloques
	bc.AddBlock([]blockchain.Transaction{
		{From: "Wendy", To: "Jose", Amount: 10},
		{From: "Bryan", To: "Carlos", Amount: 3.5},
	})

	bc.AddBlock([]blockchain.Transaction{
		{From: "Roberto", To: "Ricardo", Amount: 1.2},
	})

	// imprimir
	fmt.Println("Blockchain válida?:", bc.IsValid())
	bc.PrintPretty()
}
