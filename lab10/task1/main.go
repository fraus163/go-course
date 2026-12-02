package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	algoFlag := flag.String("algo", "SHA-256", "Алгоритм хэширования (SHA-256, MD5, SHA-512, SHA-1)")
	strFlag := flag.String("str", "", "Входная строка для хэширования")
	verifyFlag := flag.Bool("verify", false, "Режим проверки целостности")
	expectedHashFlag := flag.String("hash", "", "Ожидаемый хэш для проверки")
	flag.Parse()

	// If CLI flags were passed
	if *strFlag != "" {
		if *verifyFlag {
			if *expectedHashFlag == "" {
				fmt.Println("Ошибка: для проверки целостности необходимо указать флаг -hash")
				os.Exit(1)
			}
			ok, err := VerifyHash(*algoFlag, *strFlag, *expectedHashFlag)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
				os.Exit(1)
			}
			if ok {
				fmt.Printf("[УСПЕХ] Целостность подтверждена: строка соответствует хэшу (%s)\n", *algoFlag)
			} else {
				fmt.Printf("[ОШИБКА] Нарушение целостности: хэш не совпадает!\n")
				os.Exit(1)
			}
			return
		}

		h, err := ComputeHash(*algoFlag, *strFlag)
		if err != nil {
			fmt.Printf("Ошибка: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Алгоритм: %s\nСтрока:    %s\nХэш:       %s\n", *algoFlag, *strFlag, h)
		return
	}

	// Interactive Mode
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("==================================================")
	fmt.Println("    Лабораторная работа 10 - Задание 1: Хэширование")
	fmt.Println("==================================================")

	for {
		fmt.Println("\nВыберите действие:")
		fmt.Println("1. Вычислить хэш строки")
		fmt.Println("2. Проверить целостность данных (строка + хэш)")
		fmt.Println("3. Продемонстрировать все алгоритмы для тестовой строки")
		fmt.Println("4. Выход")
		fmt.Print("Ваш выбор (1-4): ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Введите строку: ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimRight(input, "\r\n")

			fmt.Println("Доступные алгоритмы: SHA-256 (по умолчанию), MD5, SHA-512, SHA-1")
			fmt.Print("Введите алгоритм [SHA-256]: ")
			algo, _ := reader.ReadString('\n')
			algo = strings.TrimSpace(algo)
			if algo == "" {
				algo = "SHA-256"
			}

			hashVal, err := ComputeHash(algo, input)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				fmt.Printf("\nРезультат (%s):\n%s\n", strings.ToUpper(algo), hashVal)
			}

		case "2":
			fmt.Print("Введите исходную строку: ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimRight(input, "\r\n")

			fmt.Print("Введите хэш для проверки: ")
			expectedHash, _ := reader.ReadString('\n')
			expectedHash = strings.TrimSpace(expectedHash)

			fmt.Println("Доступные алгоритмы: SHA-256 (по умолчанию), MD5, SHA-512, SHA-1")
			fmt.Print("Введите алгоритм хэширования [SHA-256]: ")
			algo, _ := reader.ReadString('\n')
			algo = strings.TrimSpace(algo)
			if algo == "" {
				algo = "SHA-256"
			}

			match, err := VerifyHash(algo, input, expectedHash)
			if err != nil {
				fmt.Printf("Ошибка проверки: %v\n", err)
			} else if match {
				fmt.Println("\n[+] УСПЕШНО: Хэш совпадает! Целостность данных подтверждена.")
			} else {
				actual, _ := ComputeHash(algo, input)
				fmt.Println("\n[-] ОШИБКА: Хэш НЕ совпадает! Данные повреждены или изменены.")
				fmt.Printf("Ожидался: %s\nПолучен:  %s\n", expectedHash, actual)
			}

		case "3":
			sample := "Hello, World! Лабораторная работа 10."
			fmt.Printf("\nТестовая строка: \"%s\"\n", sample)
			for _, a := range SupportedAlgorithms() {
				h, _ := ComputeHash(a, sample)
				fmt.Printf("%-8s: %s\n", a, h)
			}

		case "4":
			fmt.Println("Выход из программы.")
			return

		default:
			fmt.Println("Неверный ввод, повторите попытку.")
		}
	}
}
