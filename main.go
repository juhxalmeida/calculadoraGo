package main // Um package é um grupo de arquivos de código que trabalham juntos. É uma forma de organizar o programa.

import "fmt" //Significa que o programa está importando um pacote (biblioteca) chamado fmt.

func main() {
	var num1, num2 float64 //float: tipo de variável para números decimais
	var operacao string    //string: usado pra guardar texto

	fmt.Print("Digite o primeiro número: ")
	fmt.Scan(&num1) //Scan: serve para ler o que o usuário digita no teclado.

	fmt.Print("Digite o segundo número: ") //fmt.Print: função usada para mostrar texto ou valores no console (terminal).
	fmt.Scan(&num2)                        //fmt.Scan: pega o que o usuário digita no teclado e guarda em uma variável.

	fmt.Print("Escolha a operação (+ - * /): ")
	fmt.Scan(&operacao)

	switch operacao { //Switch: serve para verificar várias opções de valor (parecido com o if)
	case "+":
		fmt.Println("Resultado:", num1+num2)

	case "-":
		fmt.Println("Resultado:", num1-num2)

	case "*":
		fmt.Println("Resultado:", num1*num2)

	case "/":
		if num2 != 0 { //!= significa "diferente de", evita erro de divisão por 0.
			fmt.Println("Resultado:", num1/num2) //Println: imprimir algo no console (terminal) + ir para a próxima linha.
		} else {
			fmt.Println("Erro: divisão por zero")
		}
	}
}
