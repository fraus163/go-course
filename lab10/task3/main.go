package main

import (
	"bufio"
	"flag"
	"fmt"
	"os"
	"strings"
)

func runTwoPartyDemo() {
	fmt.Println("\n========================================================")
	fmt.Println("    ДЕМОНСТРАЦИЯ ПЕРЕДАЧИ ПОДПИСАННЫХ СООБЩЕНИЙ")
	fmt.Println("                 (Алиса -> Боб)")
	fmt.Println("========================================================")

	// Step 1: Alice generates keypair
	fmt.Println("\n[ШАГ 1] Алиса генерирует пару RSA-ключей (2048 бит)...")
	alicePriv, alicePub, err := GenerateRSAKeyPair(2048)
	if err != nil {
		fmt.Printf("Ошибка генерации: %v\n", err)
		return
	}
	_ = SavePrivateKeyToFile("alice_private.pem", alicePriv)
	_ = SavePublicKeyToFile("alice_public.pem", alicePub)
	fmt.Println("  -> Закрытый ключ сохранён в alice_private.pem (хранится у Алисы в секрете)")
	fmt.Println("  -> Открытый ключ сохранён в alice_public.pem (передан Бобу)")

	// Step 2: Alice creates and signs a message
	originalMessage := "Перевод 100 000 рублей клиенту Иванову И.И. Подтверждаю операцию."
	fmt.Printf("\n[ШАГ 2] Алиса формирует сообщение:\n  \"%s\"\n", originalMessage)

	signature, err := SignMessage(alicePriv, originalMessage)
	if err != nil {
		fmt.Printf("Ошибка подписи: %v\n", err)
		return
	}
	fmt.Println("  Алиса подписывает сообщение своим закрытым ключом:")
	fmt.Printf("  Цифровая подпись (PSS SHA-256 Base64):\n  %s\n", signature)

	// Step 3: Alice sends (message + signature) to Bob
	fmt.Println("\n[ШАГ 3] Алиса отправляет Бобу сообщение и цифровую подпись по открытому каналу.")

	// Step 4: Bob verifies original message
	fmt.Println("\n[ШАГ 4] Боб получает сообщение и подпись. Боб проверяет подпись открытым ключом Алисы:")
	bobVerified, err := VerifySignature(alicePub, originalMessage, signature)
	if err != nil {
		fmt.Printf("  Ошибка проверки: %v\n", err)
	} else if bobVerified {
		fmt.Println("  [+] РЕЗУЛЬТАТ: ПОДПИСЬ ПОДЛИННАЯ!")
		fmt.Println("      1. Авторство подтверждено: сообщение действительно отправлено Алисой.")
		fmt.Println("      2. Целостность подтверждена: сообщение не изменялось в пути.")
	} else {
		fmt.Println("  [-] РЕЗУЛЬТАТ: ПОДПИСЬ НЕВЕРНА!")
	}

	// Step 5: Eve intercepts and modifies the message
	fmt.Println("\n[ШАГ 5] Атака 'Человек посередине' (МитМ): Злоумышленник (Ева) перехватывает сообщение и меняет текст:")
	tamperedMessage := "Перевод 100 000 рублей клиенту ХАКЕРУ Х.Х. Подтверждаю операцию."
	fmt.Printf("  Поддельное сообщение:\n  \"%s\"\n", tamperedMessage)

	fmt.Println("\n[ШАГ 6] Боб проверяет подпись поддельного сообщения открытым ключом Алисы:")
	bobTamperedVerified, _ := VerifySignature(alicePub, tamperedMessage, signature)
	if bobTamperedVerified {
		fmt.Println("  [-] ОШИБКА: Поддельное сообщение прошло проверку!")
	} else {
		fmt.Println("  [!] РЕЗУЛЬТАТ: ПОДПИСЬ НЕВЕРНА (ОТКЛОНЕНО)!")
		fmt.Println("      Боб обнаружил модификацию данных. Атака успешно отражена!")
	}
}

func main() {
	demoFlag := flag.Bool("demo", false, "Запустить демонстрацию передачи сообщений между сторонами")
	genFlag := flag.Bool("genkeys", false, "Сгенерировать пару ключей RSA и сохранить в файлы")
	privOut := flag.String("privout", "private.pem", "Путь для сохранения закрытого ключа")
	pubOut := flag.String("pubout", "public.pem", "Путь для сохранения открытого ключа")
	signFlag := flag.Bool("sign", false, "Подписать сообщение")
	verifyFlag := flag.Bool("verify", false, "Проверить подпись сообщения")
	msgFlag := flag.String("msg", "", "Сообщение для подписи/проверки")
	sigFlag := flag.String("sig", "", "Цифровая подпись в Base64 для проверки")
	keyFileFlag := flag.String("keyfile", "", "Файл ключа (закрытый для sign, открытый для verify)")

	flag.Parse()

	if *demoFlag {
		runTwoPartyDemo()
		return
	}

	if *genFlag {
		priv, pub, err := GenerateRSAKeyPair(2048)
		if err != nil {
			fmt.Printf("Ошибка генерации: %v\n", err)
			os.Exit(1)
		}
		if err := SavePrivateKeyToFile(*privOut, priv); err != nil {
			fmt.Printf("Ошибка сохранения закрытого ключа: %v\n", err)
			os.Exit(1)
		}
		if err := SavePublicKeyToFile(*pubOut, pub); err != nil {
			fmt.Printf("Ошибка сохранения открытого ключа: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Ключи успешно сгенерированы:\n  Закрытый: %s\n  Открытый: %s\n", *privOut, *pubOut)
		return
	}

	if *signFlag {
		if *msgFlag == "" || *keyFileFlag == "" {
			fmt.Println("Ошибка: для -sign укажите -msg и -keyfile (закрытый ключ)")
			os.Exit(1)
		}
		priv, err := LoadPrivateKeyFromFile(*keyFileFlag)
		if err != nil {
			fmt.Printf("Ошибка загрузки закрытого ключа: %v\n", err)
			os.Exit(1)
		}
		sig, err := SignMessage(priv, *msgFlag)
		if err != nil {
			fmt.Printf("Ошибка подписи: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("Цифровая подпись (Base64):\n%s\n", sig)
		return
	}

	if *verifyFlag {
		if *msgFlag == "" || *sigFlag == "" || *keyFileFlag == "" {
			fmt.Println("Ошибка: для -verify укажите -msg, -sig и -keyfile (открытый ключ)")
			os.Exit(1)
		}
		pub, err := LoadPublicKeyFromFile(*keyFileFlag)
		if err != nil {
			fmt.Printf("Ошибка загрузки открытого ключа: %v\n", err)
			os.Exit(1)
		}
		ok, err := VerifySignature(pub, *msgFlag, *sigFlag)
		if err != nil {
			fmt.Printf("Ошибка проверки: %v\n", err)
			os.Exit(1)
		}
		if ok {
			fmt.Println("[УСПЕХ] Подпись верна! Авторство и целостность подтверждены.")
		} else {
			fmt.Println("[ОШИБКА] Подпись неверна! Сообщение подделано или ключ не соответствует.")
			os.Exit(1)
		}
		return
	}

	// Interactive Mode
	reader := bufio.NewReader(os.Stdin)
	fmt.Println("=====================================================================")
	fmt.Println("  Лабораторная работа 10 - Задание 3: Цифровая подпись и RSA ключи")
	fmt.Println("=====================================================================")

	for {
		fmt.Println("\nВыберите действие:")
		fmt.Println("1. Сгенерировать новую пару ключей RSA и сохранить в файлы")
		fmt.Println("2. Подписать сообщение закрытым ключом")
		fmt.Println("3. Проверить цифровую подпись открытым ключом")
		fmt.Println("4. Запустить демонстрацию передачи сообщений между двумя сторонами")
		fmt.Println("5. Выход")
		fmt.Print("Ваш выбор (1-5): ")

		choice, _ := reader.ReadString('\n')
		choice = strings.TrimSpace(choice)

		switch choice {
		case "1":
			fmt.Print("Имя файла закрытого ключа [private.pem]: ")
			privName, _ := reader.ReadString('\n')
			privName = strings.TrimSpace(privName)
			if privName == "" {
				privName = "private.pem"
			}

			fmt.Print("Имя файла открытого ключа [public.pem]: ")
			pubName, _ := reader.ReadString('\n')
			pubName = strings.TrimSpace(pubName)
			if pubName == "" {
				pubName = "public.pem"
			}

			fmt.Println("Генерация 2048-битного ключа RSA...")
			priv, pub, err := GenerateRSAKeyPair(2048)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
				continue
			}
			_ = SavePrivateKeyToFile(privName, priv)
			_ = SavePublicKeyToFile(pubName, pub)
			fmt.Printf("[+] Ключи успешно сохранены в %s и %s\n", privName, pubName)

		case "2":
			fmt.Print("Имя файла закрытого ключа [private.pem]: ")
			privName, _ := reader.ReadString('\n')
			privName = strings.TrimSpace(privName)
			if privName == "" {
				privName = "private.pem"
			}

			priv, err := LoadPrivateKeyFromFile(privName)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
				continue
			}

			fmt.Print("Введите сообщение для подписи: ")
			msg, _ := reader.ReadString('\n')
			msg = strings.TrimRight(msg, "\r\n")

			sig, err := SignMessage(priv, msg)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
			} else {
				fmt.Println("\n[+] Цифровая подпись создана:")
				fmt.Println(sig)
			}

		case "3":
			fmt.Print("Имя файла открытого ключа [public.pem]: ")
			pubName, _ := reader.ReadString('\n')
			pubName = strings.TrimSpace(pubName)
			if pubName == "" {
				pubName = "public.pem"
			}

			pub, err := LoadPublicKeyFromFile(pubName)
			if err != nil {
				fmt.Printf("Ошибка: %v\n", err)
				continue
			}

			fmt.Print("Введите исходное сообщение: ")
			msg, _ := reader.ReadString('\n')
			msg = strings.TrimRight(msg, "\r\n")

			fmt.Print("Введите цифровую подпись (Base64): ")
			sig, _ := reader.ReadString('\n')
			sig = strings.TrimSpace(sig)

			valid, err := VerifySignature(pub, msg, sig)
			if err != nil {
				fmt.Printf("Ошибка проверки: %v\n", err)
			} else if valid {
				fmt.Println("\n[+] ПОДПИСЬ ВЕРНА! Данные подлинны и не подвергались изменениям.")
			} else {
				fmt.Println("\n[-] ПОДПИСЬ НЕВЕРНА! Подпись не соответствует сообщению или ключу.")
			}

		case "4":
			runTwoPartyDemo()

		case "5":
			fmt.Println("Выход из программы.")
			return

		default:
			fmt.Println("Неверный ввод, повторите попытку.")
		}
	}
}
