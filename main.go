package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

func Counter(count int, t time.Time) string {
	// вставьте недостающий код
	tStr := t.Format("02.01.2006")
	return fmt.Sprintf("%d %s", count, tStr)
}
func ParseCounter(input string) (int, time.Time, error) {
	// допишите код функции
	slice := strings.Split(input, " ")
	//slice := "1 08.05.2026"
	count, err := strconv.Atoi(slice[0])
	if err != nil {
		return 0, time.Now(), err
	}

	t, err := time.Parse("02.01.2006", slice[1])
	if err != nil {
		return 0, time.Now(), err
	}
	return count, t, err
}

func Limits() (int, int, error, string) {
	//получаем имя программы
	app, err := os.Executable()
	if err != nil {
		return 0, 0, err, ""
	}
	//получаем путь и имя текстового файла
	name := filepath.Join(filepath.Dir(app), "data.txt")
	if _, err := os.Stat(name); err != nil {
		if os.IsNotExist(err) {
			//записываем начальные значения
			out := Counter(1, time.Now())
			//устанавливаем разрешение на чтение и запись 0644
			err = os.WriteFile(name, []byte(out), 0644)
			return 0, 1, err, ""
		}
		return 0, 0, err, ""
	}
	var data []byte
	//читаем файл
	data, err = os.ReadFile(name)
	if err != nil {
		return 0, 0, err, ""
	}

	counter, t, err := ParseCounter(string(data))
	if err != nil {
		return 0, 0, err, ""
	}
	//сохраняем в файл новое значене счетчика
	counter++
	//время записывается без изменений
	if err = os.WriteFile(name, []byte(Counter(counter, t)), 0644); err != nil {
		return 0, 0, err, ""
	}
	duration := time.Now().Sub(t)
	return int(duration.Hours()) / 24, counter, nil, name

}
func main() {
	days, counter, err, name := Limits()
	if err != nil {
		fmt.Println("Ошибка:", err)
		return
	}
	fmt.Printf("Количество дней: %d\nКоличество запусков: %d\n", days, counter)
	//устаеавливаем лимит в 14 дней или 50 запусков
	if days > 14 || counter > 50 {
		fmt.Println("Запросите новую версию")
		return
	}
	fmt.Println("Программа готова к работе")
	fmt.Println(name)
	fmt.Println("/Users/artur/Library/Caches/JetBrains/GoLand2026.1/tmp/GoLand/___go_build_counter")

}
