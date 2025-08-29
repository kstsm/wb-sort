package reader

import (
	"bufio"
	"io"
	"os"
)

// ReadInput читает строки из списка файлов. Если файлов не передано,
// читает данные из STDIN. Возвращает все строки в виде среза.
func ReadInput(files []string) ([]string, error) {
	var lines []string

	if len(files) == 0 {
		return readAllLines(os.Stdin)
	}

	for _, fname := range files {
		f, err := os.Open(fname)
		if err != nil {
			return nil, err
		}
		defer f.Close()

		fileLines, err := readAllLines(f)
		if err != nil {
			return nil, err
		}
		lines = append(lines, fileLines...)
	}

	return lines, nil
}

// readAllLines сканирует поток построчно, корректно обрабатывая длинные строки.
func readAllLines(r io.Reader) ([]string, error) {
	br := bufio.NewReader(r)
	var (
		lines []string
		buf   []byte
	)
	for {
		part, isPrefix, err := br.ReadLine()
		if err == io.EOF {
			if len(buf) > 0 {
				lines = append(lines, string(buf))
			}
			return lines, nil
		}
		if err != nil {
			return nil, err
		}
		buf = append(buf, part...)
		if !isPrefix {
			lines = append(lines, string(buf))
			buf = buf[:0]
		}
	}
}
