package cmd

import (
	"fmt"
	"github.com/kstsm/wb-sort/internal/parser"
	"github.com/kstsm/wb-sort/internal/reader"
	"github.com/kstsm/wb-sort/internal/sorter"
	"log"
	"os"
)

// Run выступает в роли запуска утилиты. Выполняет разбор флагов, чтение входных данных и выводит результат
// сортировки согласно переданной конфигурации. В случае ошибок выводит
// понятное сообщение и завершает процесс с ненулевым кодом.
func Run() {

	log.SetFlags(0)

	flags, err := parser.ParseFlags()
	if err != nil {
		log.Fatal("Ошибка парсинга флагов:\n", err)
	}

	lines, err := reader.ReadInput(flags.Files)
	if err != nil {
		log.Fatal("Ошибка чтения входных данных:\n", err)
	}

	cfg := flags.ToConfig()

	if cfg.CheckSorted {
		if sorter.IsSorted(lines, cfg) {
			fmt.Fprintln(os.Stdout, "Файл отсортирован")
			os.Exit(0)
		}
		log.Fatal("Файл не отсортирован")
	}

	result := sorter.Sort(lines, cfg)

	for _, line := range result {
		_, err := fmt.Fprintln(os.Stdout, line)
		if err != nil {
			log.Fatal("Ошибка вывода результата:\n", err)
		}
	}

	os.Exit(0)
}
