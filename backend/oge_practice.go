package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math/big"
	"strconv"
	"strings"
)

type taskDetails struct {
	Prompt  string      `json:"prompt"`
	Choices []string    `json:"choices,omitempty"`
	Figure  *taskFigure `json:"figure,omitempty"`
}

type taskFigure struct {
	Kind   string      `json:"kind"`
	Ticks  []int       `json:"ticks,omitempty"`
	Points []axisPoint `json:"points,omitempty"`
	Values []string    `json:"values,omitempty"`
}

// Coordinates are measured in quarters of a unit.
type axisPoint struct {
	Label string `json:"label"`
	At    int    `json:"at"`
}

type practiceSeed struct {
	task
	Solution string `json:"answer"`
}

type practiceCatalog struct {
	items []practiceSeed
	count map[string]int
}

func (c *practiceCatalog) add(kind, topic string, variant int, expression, answer string, details taskDetails) {
	c.count[kind]++
	difficulty := [3]string{"easy", "medium", "hard"}[variant%3]
	id := fmt.Sprintf("%s_%03d", kind, c.count[kind])
	c.items = append(c.items, practiceSeed{
		task:     task{ID: id, Equation: expression, Difficulty: difficulty, Kind: kind, Topic: topic, Details: &details},
		Solution: answer,
	})
}

func seedOGEPractice(ctx context.Context, tx *sql.Tx) error {
	c := practiceCatalog{count: make(map[string]int)}
	c.choices()
	c.equations()
	c.probabilities()
	data, err := json.Marshal(c.items)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO lecturemate_oge_practice (id, equation, difficulty, kind, topic, details, answer)
		SELECT id, equation, difficulty, kind, topic, details, answer
		FROM jsonb_to_recordset($1::jsonb) AS exercise(
			id text, equation text, difficulty text, kind text, topic text, details jsonb, answer text)
		ON CONFLICT (id) DO NOTHING`, data)
	return err
}

func options(variant int, correct string, distractors ...string) ([]string, string) {
	choices := append([]string{correct}, distractors...)
	shift := variant % len(choices)
	choices = append(append([]string{}, choices[len(choices)-shift:]...), choices[:len(choices)-shift]...)
	return choices, strconv.Itoa(shift + 1)
}

func (c *practiceCatalog) choices() {
	for i := range 60 {
		lo := i - 30
		correct := [3]string{fmt.Sprintf("a>%d", lo), fmt.Sprintf("a%+d>0", -lo), fmt.Sprintf("2a<%d", 2*(lo+1))}[i%3]
		choices, answer := options(i, correct, fmt.Sprintf("a<%d", lo), fmt.Sprintf("a>%d", lo+1), fmt.Sprintf(`2a\ge %d`, 2*(lo+1)))
		c.add(oge7Kind, "inequalities", i, "", answer, taskDetails{
			Prompt:  "На координатной прямой отмечено число a. Какое утверждение о нём верно?",
			Choices: choices,
			Figure: &taskFigure{Kind: "axis", Ticks: []int{4*lo - 4, 4 * lo, 4*lo + 4, 4*lo + 8},
				Points: []axisPoint{{"a", 4*lo + 2}}},
		})
	}
	for i := range 60 {
		n := 2*i - 57
		den := [3]int{10, 20, 40}[i%3]
		lo, hi := fmt.Sprintf(`\frac{%d}{%d}`, n-1, den), fmt.Sprintf(`\frac{%d}{%d}`, n+1, den)
		d := func(value int) string { return decimal(big.NewRat(int64(value), int64(den))) }
		choices, answer := options(i+1, d(n), d(n-2), d(n+2), d(n+4))
		c.add(oge7Kind, "comparison", i, lo+"<x<"+hi, answer, taskDetails{
			Prompt: "Какое из чисел удовлетворяет двойному неравенству?", Choices: choices,
		})
	}
	for i := range 48 {
		at := 4 * (i - 24)
		points := []axisPoint{{"A", at + 1}, {"B", at + 3}, {"C", at + 5}, {"D", at + 7}}
		selected := (i*3 + 1) % 4
		value := points[selected].At
		expression := decimal(big.NewRat(int64(value), 4))
		if i%2 == 0 {
			expression = fmt.Sprintf(`\frac{%d}{4}`, value)
		}
		c.add(oge7Kind, "number-line", i, expression, strconv.Itoa(selected+1), taskDetails{
			Prompt: "Какая точка соответствует указанному числу?", Choices: []string{"A", "B", "C", "D"},
			Figure: &taskFigure{Kind: "axis", Ticks: []int{at, at + 4, at + 8}, Points: points},
		})
	}
}

func (c *practiceCatalog) equations() {
	for i := range 108 {
		n := i/3 - 18
		var expression string
		root := big.NewRat(int64(2*n+1), 2)
		switch i % 3 {
		case 0:
			expression = fmt.Sprintf("6x%+d=%d", n-4, 7*n-1)
		case 1:
			expression = fmt.Sprintf("5(x%+d)=3x%+d", n-2, 7*n-9)
		case 2:
			expression = fmt.Sprintf(`\frac{3x%+d}{4}-\frac{x-2}{2}=\frac{%d}{8}`, n, 4*n+9)
		}
		c.add(oge9Kind, "linear", i, expression, root.RatString(), taskDetails{Prompt: "Решите уравнение."})
	}
	for i := range 108 {
		left, right := i/9-6, (i/3)%3+5
		if i%9 == 0 {
			right = left
		}
		a := [3]int{1, 2, 3}[i%3]
		b, constant := -a*(left+right), a*left*right
		x2 := "x^{2}"
		if a != 1 {
			x2 = strconv.Itoa(a) + x2
		}
		expression := x2
		if b != 0 {
			expression += fmt.Sprintf("%+dx", b)
		}
		if constant != 0 {
			expression += fmt.Sprintf("%+d", constant)
		}
		answer := strconv.Itoa(left)
		if right != left {
			answer += strconv.Itoa(right)
		}
		c.add(oge9Kind, "quadratic", i, expression+"=0", answer, taskDetails{
			Prompt: "Решите уравнение. Если корней два, запишите их в порядке возрастания слитно, без разделителей.",
		})
	}
}

func decimal(r *big.Rat) string {
	return strings.Replace(strings.TrimRight(strings.TrimRight(r.FloatString(6), "0"), "."), ".", ",", 1)
}

func (c *practiceCatalog) probability(topic string, i int, prompt string, numerator, denominator int, figure *taskFigure) {
	answer := big.NewRat(int64(numerator), int64(denominator)).RatString()
	c.add(oge10Kind, topic, i, "", answer, taskDetails{Prompt: prompt, Figure: figure})
}

func (c *practiceCatalog) probabilities() {
	for i := range 36 {
		a, both, b := i+8, 6+i%8, 15+i%10
		other := 100 - a - both - b
		prompt := "Области диаграммы показывают число равновозможных исходов. Найдите вероятность того, что произойдёт хотя бы одно из событий A и B."
		favorable := a + both + b
		if i%3 == 1 {
			prompt = "Области диаграммы показывают число равновозможных исходов. Найдите вероятность того, что произойдут оба события A и B."
			favorable = both
		}
		if i%3 == 2 {
			prompt = "Области диаграммы показывают число равновозможных исходов. Найдите вероятность того, что произойдёт ровно одно из событий A и B."
			favorable = a + b
		}
		c.probability("diagrams", i, prompt, favorable, 100, &taskFigure{
			Kind: "venn", Values: []string{strconv.Itoa(a), strconv.Itoa(both), strconv.Itoa(b), strconv.Itoa(other)},
		})
	}
	for i := range 36 {
		a, ab, nb := 15+i, 20+2*(i%20), 30+i%17
		values := []int{a, 100 - a, ab, 100 - ab, nb, 100 - nb}
		labels := make([]string, len(values))
		for j, value := range values {
			labels[j] = decimal(big.NewRat(int64(value), 100))
		}
		c.probability("diagrams", i, "На ветвях дерева указаны вероятности переходов. Найдите вероятность события B.", a*ab+(100-a)*nb, 10000,
			&taskFigure{Kind: "tree", Values: labels})
	}
	prompts := []string{
		"В коробке %d карандашей, из них %d зелёных. Наугад берут один карандаш. Найдите вероятность того, что он зелёный.",
		"Из %d экземпляров настольной игры %d с повреждённой упаковкой. Найдите вероятность того, что у случайно выбранной игры упаковка целая.",
		"В классе %d учеников, из них %d участвуют в шахматном турнире. Найдите вероятность того, что случайно выбранный ученик участвует в турнире.",
		"В наборе %d одинаковых на ощупь жетонов, из них %d отмечены звездой. Найдите вероятность достать жетон без звезды.",
		"Из %d маршрутов %d проходят через парк. Турист случайно выбирает один маршрут. Найдите вероятность того, что он пройдёт через парк.",
		"В библиотеке на полке %d книг, из них %d посвящены истории. С полки случайно берут одну книгу. Найдите вероятность взять книгу на другую тему.",
	}
	for j, prompt := range prompts {
		for i := range 24 {
			total := [4]int{25, 40, 50, 100}[i/6]
			marked := i + j + 2
			favorable := marked
			if j%2 != 0 {
				favorable = total - marked
			}
			c.probability("probability", i, fmt.Sprintf(prompt, total, marked), favorable, total, nil)
		}
	}
	for i := range 30 {
		p := 4 + i
		q := 7 + (i*3)%23
		pText, qText := decimal(big.NewRat(int64(p), 100)), decimal(big.NewRat(int64(q), 100))
		c.probability("theorems", i, fmt.Sprintf("Вероятность неисправности нового фонаря равна %s. Найдите вероятность того, что случайно выбранный фонарь исправен.", pText), 100-p, 100, nil)
		c.probability("theorems", i, fmt.Sprintf("Вероятности несовместных событий A и B равны %s и %s. Найдите вероятность того, что произойдёт одно из этих событий.", pText, qText), p+q, 100, nil)
		c.probability("theorems", i, fmt.Sprintf("Вероятности двух независимых событий равны %s и %s. Найдите вероятность того, что произойдут оба события.", pText, qText), p*q, 10000, nil)
	}
	for i := range 30 {
		successes := 44 + i
		prompt := fmt.Sprintf("В серии из 80 наблюдений событие произошло %d раз. Оцените его вероятность по относительной частоте.", successes)
		c.probability("theorems", i, prompt, successes, 80, nil)
	}
}
