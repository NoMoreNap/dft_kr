package main

import (
	"bufio"
	"encoding/csv"
	"errors"
	"fmt"
	"math"
	"os"
	"strconv"
	"strings"

	"study/dft"
)

type SpectrumPoint struct {
	Index     int
	Real      float64
	Imaginary float64
	Amplitude float64
	Phase     float64
}

func main() {
	reader := bufio.NewReader(os.Stdin)

	fmt.Println("Программа вычисления дискретного преобразования Фурье")

	for {
		samples, ok := inputSamples(reader)
		if !ok {
			fmt.Println("Работа программы завершена.")
			return
		}

		if handleSamples(reader, samples) {
			fmt.Println("Работа программы завершена.")
			return
		}
	}
}

func inputSamples(reader *bufio.Reader) ([]float64, bool) {
	for {
		fmt.Println()
		fmt.Println("Выберите способ ввода исходных данных:")
		fmt.Println("1 - Ввести ряд чисел с клавиатуры")
		fmt.Println("2 - Загрузить ряд чисел из файла")
		fmt.Println("0 - Выход")

		switch readLine(reader, "Ваш выбор: ") {
		case "1":
			samples, err := readSamplesFromKeyboard(reader)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			return samples, true
		case "2":
			samples, err := readSamplesFromFile(reader)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			return samples, true
		case "0":
			return nil, false
		default:
			fmt.Println("Неизвестная команда.")
		}
	}
}

func handleSamples(reader *bufio.Reader, samples []float64) bool {
	var spectrum []SpectrumPoint

	for {
		fmt.Println()
		fmt.Println("Меню обработки данных:")
		fmt.Println("1 - Показать исходную выборку")
		fmt.Println("2 - Скорректировать исходную выборку")
		fmt.Println("3 - Вычислить ДПФ")
		fmt.Println("4 - Показать результат ДПФ")
		fmt.Println("5 - Сохранить исходную выборку в файл")
		fmt.Println("6 - Сохранить результат ДПФ в файл")
		fmt.Println("7 - Ввести другой набор данных")
		fmt.Println("0 - Выход")

		switch readLine(reader, "Ваш выбор: ") {
		case "1":
			printSamples(samples)
		case "2":
			samples = editSamples(reader, samples)
			spectrum = nil
		case "3":
			spectrum = buildSpectrum(samples)
			fmt.Println("ДПФ вычислено.")
			printSpectrum(spectrum)
		case "4":
			if len(spectrum) == 0 {
				fmt.Println("Результат отсутствует. Сначала выполните вычисление ДПФ.")
				continue
			}
			printSpectrum(spectrum)
		case "5":
			if err := saveSamples(reader, samples); err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Исходная выборка сохранена.")
			}
		case "6":
			if len(spectrum) == 0 {
				fmt.Println("Результат отсутствует. Сначала выполните вычисление ДПФ.")
				continue
			}
			if err := saveSpectrum(reader, spectrum); err != nil {
				fmt.Println("Ошибка:", err)
			} else {
				fmt.Println("Результат ДПФ сохранен.")
			}
		case "7":
			return false
		case "0":
			return true
		default:
			fmt.Println("Неизвестная команда.")
		}
	}
}

func readSamplesFromKeyboard(reader *bufio.Reader) ([]float64, error) {
	line := readLine(reader, "Введите числа через пробел, запятую или точку с запятой: ")
	return parseNumbers(line)
}

func readSamplesFromFile(reader *bufio.Reader) ([]float64, error) {
	path := readLine(reader, "Введите путь к файлу: ")
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}

	return parseNumbers(string(data))
}

func parseNumbers(text string) ([]float64, error) {
	parts := strings.FieldsFunc(text, func(r rune) bool {
		return r == ' ' || r == '\n' || r == '\r' || r == '\t' || r == ',' || r == ';'
	})

	numbers := make([]float64, 0, len(parts))
	for _, part := range parts {
		value, err := strconv.ParseFloat(strings.TrimSpace(part), 64)
		if err != nil {
			return nil, fmt.Errorf("не удалось прочитать число %q", part)
		}
		numbers = append(numbers, value)
	}

	if len(numbers) == 0 {
		return nil, errors.New("выборка не должна быть пустой")
	}

	return numbers, nil
}

func editSamples(reader *bufio.Reader, samples []float64) []float64 {
	for {
		fmt.Println()
		printSamples(samples)
		fmt.Println("Коррекция выборки:")
		fmt.Println("1 - Изменить элемент")
		fmt.Println("2 - Добавить элемент в конец")
		fmt.Println("3 - Вставить элемент по индексу")
		fmt.Println("4 - Удалить элемент")
		fmt.Println("5 - Полностью заменить выборку")
		fmt.Println("0 - Вернуться в меню обработки")

		switch readLine(reader, "Ваш выбор: ") {
		case "1":
			index, err := readIndex(reader, "Введите индекс элемента: ", len(samples), false)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			value, err := readFloat(reader, "Введите новое значение: ")
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			samples[index] = value
		case "2":
			value, err := readFloat(reader, "Введите новое значение: ")
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			samples = append(samples, value)
		case "3":
			index, err := readIndex(reader, "Введите индекс вставки: ", len(samples), true)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			value, err := readFloat(reader, "Введите новое значение: ")
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
				samples = append(samples, 0)
				copy(samples[index+1:], samples[index:])
				samples[index] = value
		case "4":
			if len(samples) == 1 {
				fmt.Println("Нельзя удалить последний элемент выборки.")
				continue
			}
			index, err := readIndex(reader, "Введите индекс удаляемого элемента: ", len(samples), false)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			samples = append(samples[:index], samples[index+1:]...)
		case "5":
			updated, err := readSamplesFromKeyboard(reader)
			if err != nil {
				fmt.Println("Ошибка:", err)
				continue
			}
			samples = updated
		case "0":
			return samples
		default:
			fmt.Println("Неизвестная команда.")
		}
	}
}

func buildSpectrum(samples []float64) []SpectrumPoint {
	values := dft.DiscreteFourierTransform(samples)
	spectrum := make([]SpectrumPoint, len(values))

	for index, value := range values {
		spectrum[index] = SpectrumPoint{
			Index:     index,
			Real:      real(value),
			Imaginary: imag(value),
			Amplitude: math.Hypot(real(value), imag(value)),
			Phase:     math.Atan2(imag(value), real(value)),
		}
	}

	return spectrum
}

func printSamples(samples []float64) {
	fmt.Println()
	fmt.Println("Исходная выборка:")
	fmt.Printf("%-8s %-16s\n", "Индекс", "Значение")
	for index, value := range samples {
		fmt.Printf("%-8d %-16.8f\n", index, value)
	}
}

func printSpectrum(spectrum []SpectrumPoint) {
	fmt.Println()
	fmt.Println("Результат ДПФ:")
	fmt.Printf("%-8s %-16s %-16s %-16s %-16s\n", "k", "Re", "Im", "Амплитуда", "Фаза")
	for _, point := range spectrum {
		fmt.Printf(
			"%-8d %-16.8f %-16.8f %-16.8f %-16.8f\n",
			point.Index,
			point.Real,
			point.Imaginary,
			point.Amplitude,
			point.Phase,
		)
	}
}

func saveSamples(reader *bufio.Reader, samples []float64) error {
	path := readLine(reader, "Введите путь для сохранения исходной выборки: ")
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := bufio.NewWriter(file)
	defer writer.Flush()

	for _, value := range samples {
		if _, err := fmt.Fprintln(writer, strconv.FormatFloat(value, 'f', -1, 64)); err != nil {
			return err
		}
	}

	return nil
}

func saveSpectrum(reader *bufio.Reader, spectrum []SpectrumPoint) error {
	path := readLine(reader, "Введите путь для сохранения результата ДПФ: ")
	file, err := os.Create(path)
	if err != nil {
		return err
	}
	defer file.Close()

	writer := csv.NewWriter(file)
	defer writer.Flush()

	if err := writer.Write([]string{"k", "real", "imaginary", "amplitude", "phase"}); err != nil {
		return err
	}

	for _, point := range spectrum {
		record := []string{
			strconv.Itoa(point.Index),
			strconv.FormatFloat(point.Real, 'f', -1, 64),
			strconv.FormatFloat(point.Imaginary, 'f', -1, 64),
			strconv.FormatFloat(point.Amplitude, 'f', -1, 64),
			strconv.FormatFloat(point.Phase, 'f', -1, 64),
		}
		if err := writer.Write(record); err != nil {
			return err
		}
	}

	return writer.Error()
}

func readLine(reader *bufio.Reader, prompt string) string {
	fmt.Print(prompt)
	line, _ := reader.ReadString('\n')
	return strings.TrimSpace(line)
}

func readFloat(reader *bufio.Reader, prompt string) (float64, error) {
	text := readLine(reader, prompt)
	value, err := strconv.ParseFloat(text, 64)
	if err != nil {
		return 0, fmt.Errorf("некорректное число %q", text)
	}
	return value, nil
}

func readIndex(reader *bufio.Reader, prompt string, length int, allowEnd bool) (int, error) {
	text := readLine(reader, prompt)
	index, err := strconv.Atoi(text)
	if err != nil {
		return 0, fmt.Errorf("некорректный индекс %q", text)
	}

	maxIndex := length - 1
	if allowEnd {
		maxIndex = length
	}

	if index < 0 || index > maxIndex {
		return 0, fmt.Errorf("индекс должен быть в диапазоне от 0 до %d", maxIndex)
	}

	return index, nil
}
