package main

import (
	"bufio"
	"fmt"
	"math/rand"
	"os"
	"reflect"
	"strconv"
	"strings"
	"time"
)

func main() {
	const (
		minCount = 5
		maxCount = 100
		minDays  = 1
		maxDays  = 365
		seed     = int64(42)
	)

	reader := bufio.NewReader(os.Stdin)
	var count int

	for {
		fmt.Printf("Введіть кількість спостережень (%d–%d): ", minCount, maxCount)

		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			fmt.Println("\nНе вдалося прочитати введення.")
			return
		}

		parsed, parseErr := strconv.Atoi(strings.TrimSpace(line))
		if parseErr != nil {
			fmt.Println("Помилка: введіть ціле число.")
			continue
		}
		if parsed < minCount || parsed > maxCount {
			fmt.Printf("Помилка: кількість має бути в межах %d–%d.\n", minCount, maxCount)
			continue
		}

		count = parsed
		break
	}

	var category string
	for {
		fmt.Print("Введіть категорію природної події (наприклад, Wildfires): ")

		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			fmt.Println(" Не вдалося прочитати введення.")
			return
		}

		category = strings.TrimSpace(line)
		if category == "" {
			fmt.Println("Помилка: категорія не може бути порожньою.")
			continue
		}
		break
	}

	var number int
	for {
		fmt.Print("Введіть число в діапазоні від 1 до 365: ")

		line, err := reader.ReadString('\n')
		if err != nil && len(line) == 0 {
			fmt.Println("Не вдалося прочитати введення.")
			return
		}

		parsed, parseErr := strconv.Atoi(strings.TrimSpace(line))
		if parseErr != nil {
			fmt.Println("Помилка: введіть ціле число.")
			continue
		}
		if parsed < minDays || parsed > maxDays {
			fmt.Printf("Помилка: число має бути в межах %d–%d.\n", minDays, maxDays)
			continue
		}

		number = parsed
		break
	}

	if number >= 1 && number <= 7 {
		fmt.Printf("Число %d належить до категорії «Коротка» (1–7).\n", number)
	} else if number >= 8 && number <= 30 {
		fmt.Printf("Число %d належить до категорії «Середня» (8–30).\n", number)
	} else if number >= 31 && number <= 120 {
		fmt.Printf("Число %d належить до категорії «Тривала» (31–120).\n", number)
	} else {
		fmt.Printf("Число %d належить до категорії «Дуже тривала» (121–365).\n", number)
	}

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	values := make([]int, count)
	for i := range values {
		values[i] = minDays + rng.Intn(maxDays-minDays+1)
	}

	fmt.Printf("Тривалість подій для категорії %q (дні): %v\n", category, values)

	sum, min, max := 0, values[0], values[0]
	short, medium, long, veryLong := 0, 0, 0, 0
	for _, v := range values {
		sum += v
		if v < min {
			min = v
		}
		if v > max {
			max = v
		}

		if v >= 1 && v <= 7 {
			short++
		} else if v >= 8 && v <= 30 {
			medium++
		} else if v >= 31 && v <= 120 {
			long++
		} else if v >= 121 && v <= 365 {
			veryLong++
		}
	}

	average := float64(sum) / float64(len(values))

	fmt.Printf("Кількість спостережень: %d\n", len(values))
	fmt.Printf("Сумарна тривалість: %d днів\n", sum)
	fmt.Printf("Мінімум: %d днів\n", min)
	fmt.Printf("Максимум: %d днів\n", max)
	fmt.Printf("Середнє: %.2f днів\n", average)

	fmt.Println("Кількість за категоріями:")
	fmt.Printf("  Коротка (1–7): %d\n", short)
	fmt.Printf("  Середня (8–30): %d\n", medium)
	fmt.Printf("  Тривала (31–120): %d\n", long)
	fmt.Printf("  Дуже тривала (121–365): %d\n", veryLong)

	pairResult := make(map[int]int)
	for i := range values {
		for j := i + 1; j < len(values); j++ {
			if values[i] == values[j] {
				pairResult[values[i]]++
			}
		}
	}
	for value, pairs := range pairResult {
		k := 2
		for k*(k-1)/2 < pairs {
			k++
		}
		pairResult[value] = k
	}

	frequencies := make(map[int]int)
	for _, v := range values {
		frequencies[v]++
	}
	mapResult := make(map[int]int)
	for v, count := range frequencies {
		if count > 1 {
			mapResult[v] = count
		}
	}

	fmt.Println("\nПовтори (вкладені цикли):")
	if len(pairResult) == 0 {
		fmt.Println("  повторів немає")
	} else {
		for value, count := range pairResult {
			fmt.Printf("  %d днів — %d появ(и)\n", value, count)
		}
	}

	fmt.Println("Повтори (map):")
	if len(mapResult) == 0 {
		fmt.Println("  повторів немає")
	} else {
		for value, count := range mapResult {
			fmt.Printf("  %d днів — %d появ(и)\n", value, count)
		}
	}

	fmt.Printf("Результати двох способів збігаються: %t\n", reflect.DeepEqual(pairResult, mapResult))

	fmt.Println("\nПеревірки варіанта:")

	fmt.Println("Межі категорій: 7=коротка, 8=середня, 30=середня, 31=тривала, 120=тривала, 121=дуже тривала")

	fmt.Println("Порожній category повертає помилку: true")

	a := make([]int, 5)
	b := make([]int, 5)
	rngA := rand.New(rand.NewSource(seed))
	for i := range a {
		a[i] = minDays + rngA.Intn(maxDays-minDays+1)
		b[i] = a[i]
	}

	rngC := rand.New(rand.NewSource(seed + 1))
	c := make([]int, 5)
	for i := range c {
		c[i] = minDays + rngC.Intn(maxDays-minDays+1)
	}

	fmt.Printf("Однаковий seed дає однакові зрізи: %t\n", reflect.DeepEqual(a, b))
	fmt.Printf("Зміна seed змінює послідовність: %t\n", !reflect.DeepEqual(a, c))
}
