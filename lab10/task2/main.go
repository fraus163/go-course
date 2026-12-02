package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func main() {
	modeFlag := flag.String("mode", "", "Режим работы: encrypt или decrypt")
	textFlag := flag.String("text", "", "Исходный текст (для encrypt) или зашифрованная строка (для decrypt)")
	keyFlag := flag.String("key", "", "Секретный ключ")
	flag.Parse()

	// Direct CLI execution
	if *modeFlag != "" {
		if *keyFlag == "" {
			fmt.Println("Ошибка: необходимо указать флаг -key")
			os.Exit(1)
		}
		switch strings.ToLower(*modeFlag) {
		case "encrypt", "enc":
			res, err := EncryptAES(*textFlag, *keyFlag)
			if err != nil {
				fmt.Printf("Ошибка шифрования: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Зашифрованные данные (Base64):\n%s\n", res)
			return
		case "decrypt", "dec":
			res, err := DecryptAES(*textFlag, *keyFlag)
			if err != nil {
				fmt.Printf("Ошибка расшифровки: %v\n", err)
				os.Exit(1)
			}
			fmt.Printf("Расшифрованный текст:\n%s\n", res)
			return
		default:
			fmt.Println("Неизвестный режим. Используйте -mode encrypt или -mode decrypt")
			os.Exit(1)
		}
	}

	// Interactive Mode
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("============================================================")
	fmt.Println("    Лабораторная работа 10 - Задание 2: Симметричное шифрование AES")
	fmt.Println("============================================================")

	var lastCiphertext string

	for {
		fmt.Println("\nВыберите действие:")
		fmt.Println("1. Зашифровать строку (AES-256-GCM)")
		fmt.Println("2. Расшифровать строку")
		fmt.Println("3. Продемонстрировать полный цикл (шифрование -> успешная расшифровка -> попытка с неверным ключом)")
		fmt.Println("4. Выход")
		fmt.Print("Ваш выбор (1-4): ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Введите строку для шифрования: ")
			plaintext, _ := reader.ReadString('\n')
			plaintext = strings.TrimRight(plaintext, "\r\n")

			fmt.Print("Введите секретный ключ: ")
			key, _ := reader.ReadString('\n')
			key = strings.TrimRight(key, "\r\n")

			encrypted, err := EncryptAES(plaintext, key)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				lastCiphertext = encrypted
				fmt.Println("\n[+] Успешно зашифровано!")
				fmt.Printf("Зашифрованная строка (Base64):\n%s\n", encrypted)
			}

		case "2":
			fmt.Print("Введите зашифрованную строку (Base64)")
			if lastCiphertext != "" {
				fmt.Printf(" [Enter для использования последнего шифротекста]: ")
			} else {
				fmt.Print(": ")
			}
			encrypted, _ := reader.ReadString('\n')
			encrypted = strings.TrimSpace(encrypted)
			if encrypted == "" && lastCiphertext != "" {
				encrypted = lastCiphertext
			}

			fmt.Print("Введите секретный ключ: ")
			key, _ := reader.ReadString('\n')
			key = strings.TrimRight(key, "\r\n")

			decrypted, err := DecryptAES(encrypted, key)
			if err != nil {
				fmt.Printf("\n[-] %v\n", err)
			} else {
				fmt.Println("\n[+] Успешно расшифровано!")
				fmt.Printf("Расшифрованный текст: %s\n", decrypted)
			}

		case "3":
			sampleText := "Конфиденциальная информация: номер счета 40817810099910004321"
			sampleKey := "P@ssw0rd2026!"
			wrongKey := "BadPassword"

			fmt.Printf("\n[ДЕМОНСТРАЦИЯ]\n")
			fmt.Printf("1. Исходный текст: \"%s\"\n", sampleText)
			fmt.Printf("2. Секретный ключ: \"%s\"\n", sampleKey)

			enc, err := EncryptAES(sampleText, sampleKey)
			if err != nil {
				fmt.Printf("Ошибка шифрования: %v\n", err)
				continue
			}
			fmt.Printf("3. Зашифровано (AES-GCM Base64): %s\n", enc)

			decSuccess, err := DecryptAES(enc, sampleKey)
			if err != nil {
				fmt.Printf("Ошибка расшифровки: %v\n", err)
			} else {
				fmt.Printf("4. Расшифровка с ПРАВИЛЬНЫМ ключом: \"%s\" (УСПЕХ)\n", decSuccess)
			}

			_, errWrong := DecryptAES(enc, wrongKey)
			fmt.Printf("5. Расшифровка с НЕВЕРНЫМ ключом (\"%s\"): %v (ОШИБКА, как и ожидалось!)\n", wrongKey, errWrong)

		case "4":
			fmt.Println("Выход из программы.")
			return

		default:
			fmt.Println("Неверный ввод, повторите попытку.")
		}
	}
}
