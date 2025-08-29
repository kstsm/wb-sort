package parser

import (
	"flag"
	"fmt"
	"github.com/kstsm/wb-sort/internal/sorter"
	"os"
	"strings"
)

// Flags описывает набор флагов командной строки, поддерживаемых утилитой.
type Flags struct {
	Column       int
	Numeric      bool
	Reverse      bool
	Unique       bool
	Month        bool
	IgnoreBlanks bool
	CheckSorted  bool
	Human        bool
	Files        []string
}

// ParseFlags разбирает аргументы командной строки и возвращает структуру Flags.
// Поддерживает короткие комбинированные флаги (например, -nr) и различные формы -k.
func ParseFlags() (*Flags, error) {
	flags := &Flags{}

	fs := flag.NewFlagSet(os.Args[0], flag.ContinueOnError)
	fs.Usage = func() { printUsage() }

	fs.IntVar(&flags.Column, "k", 0, "сортировать по колонке (0 = вся строка)")
	fs.BoolVar(&flags.Numeric, "n", false, "сортировка по числовому значению")
	fs.BoolVar(&flags.Reverse, "r", false, "сортировка в обратном порядке")
	fs.BoolVar(&flags.Unique, "u", false, "только уникальные строки")
	fs.BoolVar(&flags.Month, "M", false, "сортировка по названию месяца")
	fs.BoolVar(&flags.IgnoreBlanks, "b", false, "игнорировать хвостовые пробелы (trailing blanks)")
	fs.BoolVar(&flags.CheckSorted, "c", false, "проверить отсортированность")
	fs.BoolVar(&flags.Human, "h", false, "human-readable сортировка (K, M, G, KB, MB, ...)")

	normalized := normalizeArgs(os.Args[1:])
	if err := fs.Parse(normalized); err != nil {
		return nil, err
	}

	flags.Files = fs.Args()

	if err := validateFlags(flags); err != nil {
		return nil, err
	}

	return flags, nil
}

func normalizeArgs(args []string) []string {
	var out []string
	for i := 0; i < len(args); i++ {
		arg := args[i]
		if !strings.HasPrefix(arg, "-") || arg == "-" || arg == "--" {
			out = append(out, arg)
			continue
		}

		if strings.HasPrefix(arg, "-k") && len(arg) > 2 {
			val := arg[2:]
			if strings.HasPrefix(val, "=") {
				val = val[1:]
			}
			out = append(out, "-k", val)
			continue
		}

		if arg == "-k" {
			out = append(out, arg)
			if i+1 < len(args) {
				out = append(out, args[i+1])
				i++
			}
			continue
		}

		if len(arg) > 2 && !strings.HasPrefix(arg, "--") {
			for _, r := range arg[1:] {
				out = append(out, "-"+string(r))
			}
			continue
		}

		out = append(out, arg)
	}
	return out
}

// ToConfig преобразует Flags в sorter.Config для последующей сортировки.
func (f *Flags) ToConfig() sorter.Config {
	return sorter.Config{
		Column:       f.Column,
		Numeric:      f.Numeric,
		Reverse:      f.Reverse,
		Unique:       f.Unique,
		Month:        f.Month,
		IgnoreBlanks: f.IgnoreBlanks,
		CheckSorted:  f.CheckSorted,
		Human:        f.Human,
	}
}

func validateFlags(flags *Flags) error {
	if flags.Numeric && flags.Month {
		return fmt.Errorf("флаги -n и -M не могут использоваться одновременно")
	}
	if flags.Numeric && flags.Human {
		return fmt.Errorf("флаги -n и -h не могут использоваться одновременно")
	}
	if flags.Month && flags.Human {
		return fmt.Errorf("флаги -M и -h не могут использоваться одновременно")
	}
	if flags.Column < 0 {
		return fmt.Errorf("номер колонки должен быть положительным числом")
	}

	return nil
}

func printUsage() {
	fmt.Fprintf(os.Stderr, "Использование: %s [флаги] [файл...]\n", os.Args[0])
	fmt.Fprintf(os.Stderr, "Флаги: -k, -n, -r, -u, -M, -b, -c, -h\n")
	fmt.Fprintf(os.Stderr, "Поддерживаются комбинации: -nr, -ur, -Mn и т.д.\n")
}
