package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"math/big"
	"strconv"
	"strings"
)

type taskDetails struct {
	Prompt  string      `json:"prompt"`
	Choices []string    `json:"choices,omitempty"`
	Figure  *taskFigure `json:"figure,omitempty"`
	Hint    string      `json:"hint,omitempty"`
}

type taskFigure struct {
	Kind   string      `json:"kind"`
	Ticks  []int       `json:"ticks,omitempty"`
	Points []axisPoint `json:"points,omitempty"`
	Values []string    `json:"values,omitempty"`
	Graphs []graphPlot `json:"graphs,omitempty"`
}

type graphPoint struct {
	X float64 `json:"x"`
	Y float64 `json:"y"`
}

type graphPlot struct {
	Label  string       `json:"label"`
	Points []graphPoint `json:"points"`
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
	c.graphs()
	c.formulas()
	c.inequalities()
	c.progressions()
	c.choiceExtras()
	c.probabilityExtras()
	c.transforms()
	data, err := json.Marshal(c.items)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx, `
		INSERT INTO lecturemate_oge_practice (id, equation, difficulty, kind, topic, details, answer)
		SELECT id, equation, difficulty, kind, topic, details, answer
		FROM jsonb_to_recordset($1::jsonb) AS exercise(
			id text, equation text, difficulty text, kind text, topic text, details jsonb, answer text)
		ON CONFLICT (id) DO UPDATE SET
			equation = EXCLUDED.equation, difficulty = EXCLUDED.difficulty,
			topic = EXCLUDED.topic, details = EXCLUDED.details, answer = EXCLUDED.answer`, data)
	return err
}

func graphPoints(fn func(float64) float64) []graphPoint {
	points := make([]graphPoint, 0, 33)
	for i := -16; i <= 16; i++ {
		x := float64(i) / 4
		points = append(points, graphPoint{X: x, Y: fn(x)})
	}
	return points
}

func hyperbola(k float64) func(float64) float64 {
	return func(x float64) float64 {
		if x == 0 {
			return math.Copysign(1e6, k)
		}
		return k / x
	}
}

type graphDef struct {
	key     int
	formula string
	fn      func(float64) float64
}

// matchingTask orders the choices and the graphs and returns the figure,
// the choice list and the answer — the choice number for each graph in turn.
func matchingTask(defs []graphDef, choiceShift, graphShift int) ([]graphPlot, []string, string) {
	count := len(defs)
	choices := make([]string, count)
	for j := range defs {
		choices[j] = defs[(j+choiceShift)%count].formula
	}
	graphs := make([]graphPlot, count)
	answer := make([]string, count)
	for j := range defs {
		def := defs[(j+graphShift)%count]
		graphs[j] = graphPlot{Label: strconv.Itoa(j + 1), Points: graphPoints(def.fn)}
		for k := range defs {
			if defs[(k+choiceShift)%count].key == def.key {
				answer[j] = strconv.Itoa(k + 1)
				break
			}
		}
	}
	return graphs, choices, strings.Join(answer, " ")
}

func (c *practiceCatalog) graphs() {
	// The graph order is intentionally shuffled. The answer is the option
	// number for each graph, in the order shown in the figure.
	graphs := []graphPlot{
		{Label: "1", Points: graphPoints(func(x float64) float64 { return 1 - x*x })},
		{Label: "2", Points: graphPoints(func(x float64) float64 { return x + 1 })},
		{Label: "3", Points: graphPoints(func(x float64) float64 { return 1 - x })},
		{Label: "4", Points: graphPoints(func(x float64) float64 { return x*x - 1 })},
	}
	c.add(oge11Kind, "graphs", 0, "", "3 4 2 1", taskDetails{
		Prompt:  "Установите соответствие между графиками функций и формулами. Запишите номера формул в порядке графиков, например: 1 2 3 4.",
		Choices: []string{"y = x^{2} - 1", "y = -x + 1", "y = -x^{2} + 1", "y = x + 1"},
		Figure:  &taskFigure{Kind: "graphs", Graphs: graphs},
	})

	promptMatch := "Установите соответствие между графиками функций и формулами. Запишите номера формул в порядке графиков, например: 1 2 3."
	parabolas := []graphDef{
		{0, "y = x^{2} - 2", func(x float64) float64 { return x*x - 2 }},
		{0, "y = -x^{2} + 2", func(x float64) float64 { return 2 - x*x }},
		{0, "y = x^{2} + 1", func(x float64) float64 { return x*x + 1 }},
		{0, "y = -x^{2} - 1", func(x float64) float64 { return -x*x - 1 }},
		{0, "y = x^{2} - 3", func(x float64) float64 { return x*x - 3 }},
		{0, "y = -x^{2} + 3", func(x float64) float64 { return 3 - x*x }},
		{0, "y = x^{2} - 1", func(x float64) float64 { return x*x - 1 }},
		{0, "y = -x^{2} + 1", func(x float64) float64 { return 1 - x*x }},
		{0, "y = x^{2} + 2", func(x float64) float64 { return x*x + 2 }},
		{0, "y = -x^{2} - 2", func(x float64) float64 { return -x*x - 2 }},
		{0, "y = x^{2} - 4", func(x float64) float64 { return x*x - 4 }},
		{0, "y = -x^{2} + 4", func(x float64) float64 { return 4 - x*x }},
	}
	lines := []graphDef{
		{1, "y = x + 1", func(x float64) float64 { return x + 1 }},
		{1, "y = -x + 1", func(x float64) float64 { return 1 - x }},
		{1, "y = 2x - 1", func(x float64) float64 { return 2*x - 1 }},
		{1, "y = -2x + 1", func(x float64) float64 { return 1 - 2*x }},
		{1, "y = x - 2", func(x float64) float64 { return x - 2 }},
		{1, "y = -x - 1", func(x float64) float64 { return -x - 1 }},
		{1, "y = 3x - 2", func(x float64) float64 { return 3*x - 2 }},
		{1, "y = -3x + 2", func(x float64) float64 { return 2 - 3*x }},
		{1, "y = x + 3", func(x float64) float64 { return x + 3 }},
		{1, "y = -x + 3", func(x float64) float64 { return 3 - x }},
		{1, "y = 2x - 3", func(x float64) float64 { return 2*x - 3 }},
		{1, "y = -2x + 3", func(x float64) float64 { return 3 - 2*x }},
	}
	curves := []graphDef{
		{2, `y = \frac{3}{x}`, hyperbola(3)},
		{2, `y = -\frac{2}{x}`, hyperbola(-2)},
		{2, `y = \frac{4}{x}`, hyperbola(4)},
		{2, `y = -\frac{4}{x}`, hyperbola(-4)},
		{2, `y = \frac{6}{x}`, hyperbola(6)},
		{2, `y = -\frac{6}{x}`, hyperbola(-6)},
		{2, `y = -\frac{3}{x}`, hyperbola(-3)},
		{2, `y = \frac{8}{x}`, hyperbola(8)},
		{2, `y = -\frac{8}{x}`, hyperbola(-8)},
		{2, `y = \frac{12}{x}`, hyperbola(12)},
		{2, `y = -\frac{12}{x}`, hyperbola(-12)},
		{2, `y = \frac{2}{x}`, hyperbola(2)},
	}
	for i := range 12 {
		defs := []graphDef{
			parabolas[i],
			lines[(i*5+3)%len(lines)],
			curves[(i*7+1)%len(curves)],
		}
		graphs, choices, answer := matchingTask(defs, i%3, (i+1)%3)
		c.add(oge11Kind, "graphs", i, "", answer, taskDetails{
			Prompt:  promptMatch,
			Choices: choices,
			Figure:  &taskFigure{Kind: "graphs", Graphs: graphs},
		})
	}

	type hyperbolaSet struct {
		p, q int
	}
	hyperbolaFormula := func(h hyperbolaSet) string {
		sign := ""
		if h.p < 0 {
			sign = "-"
		}
		if h.q == 1 {
			return fmt.Sprintf(`y = %s\frac{%d}{x}`, sign, abs(h.p))
		}
		return fmt.Sprintf(`y = %s\frac{1}{%dx}`, sign, h.q)
	}
	triples := [][3]hyperbolaSet{
		{{-2, 1}, {2, 1}, {1, 2}},
		{{-3, 1}, {3, 1}, {1, 3}},
		{{-4, 1}, {4, 1}, {2, 1}},
		{{-6, 1}, {6, 1}, {3, 1}},
		{{-8, 1}, {8, 1}, {4, 1}},
		{{-12, 1}, {12, 1}, {6, 1}},
		{{2, 1}, {4, 1}, {-4, 1}},
		{{-2, 1}, {-4, 1}, {4, 1}},
		{{3, 1}, {6, 1}, {-3, 1}},
		{{-3, 1}, {-6, 1}, {6, 1}},
		{{2, 1}, {-3, 1}, {6, 1}},
		{{-2, 1}, {3, 1}, {-6, 1}},
	}
	for i, triple := range triples {
		defs := make([]graphDef, 3)
		for j, h := range triple {
			defs[j] = graphDef{j, hyperbolaFormula(h), hyperbola(float64(h.p) / float64(h.q))}
		}
		graphs, choices, answer := matchingTask(defs, i%3, (i/3+1)%3)
		c.add(oge11Kind, "graphs", i+12, "", answer, taskDetails{
			Prompt:  promptMatch,
			Choices: choices,
			Figure:  &taskFigure{Kind: "graphs", Graphs: graphs},
		})
	}

	signChoices := []string{"k < 0, b > 0", "k > 0, b > 0", "k < 0, b < 0"}
	signTriples := [][3][2]int{
		{{-1, 2}, {2, 1}, {-2, -1}},
		{{-2, 3}, {1, 2}, {-3, -2}},
		{{-1, 4}, {3, 1}, {-2, -3}},
		{{-3, 1}, {2, 3}, {-1, -2}},
		{{-2, 2}, {3, 2}, {-3, -1}},
		{{-1, 3}, {1, 4}, {-2, -2}},
		{{-2, 4}, {2, 2}, {-1, -3}},
		{{-3, 2}, {1, 1}, {-2, -4}},
		{{-1, 1}, {3, 3}, {-3, -2}},
		{{-2, 1}, {2, 4}, {-1, -1}},
		{{-3, 3}, {3, 2}, {-2, -3}},
		{{-2, 3}, {1, 3}, {-3, -1}},
	}
	for i, triple := range signTriples {
		defs := make([]graphDef, 3)
		for j, kb := range triple {
			k, b := kb[0], kb[1]
			defs[j] = graphDef{j, "", func(x float64) float64 { return float64(k)*x + float64(b) }}
		}
		graphs, _, answer := matchingTask(defs, 0, i%3)
		c.add(oge11Kind, "graphs", i+24, "", answer, taskDetails{
			Prompt:  "На рисунке изображены графики вида y = kx + b. Установите соответствие между графиками функций и знаками коэффициентов k и b. Запишите номера вариантов в порядке графиков, например: 1 2 3.",
			Choices: signChoices,
			Figure:  &taskFigure{Kind: "graphs", Graphs: graphs},
		})
	}
}

func abs(n int) int {
	if n < 0 {
		return -n
	}
	return n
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
		frac := func(num int) string {
			r := big.NewRat(int64(num), int64(den))
			return fmt.Sprintf(`\frac{%d}{%d}`, r.Num().Int64(), r.Denom().Int64())
		}
		lo, hi := frac(n-1), frac(n+1)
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
	pairs := make([][2]int, 0, 108)
	for sum := -24; len(pairs) < 108 && sum <= 24; sum++ {
		for left := -12; left <= 12 && len(pairs) < 108; left++ {
			right := sum - left
			if right < left || right > 12 {
				continue
			}
			pairs = append(pairs, [2]int{left, right})
		}
	}
	for i, pair := range pairs {
		left, right := pair[0], pair[1]
		b, constant := -(left + right), left*right
		expression := "x^{2}"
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

func (c *practiceCatalog) formulas() {
	add := func(i int, prompt, hint string, answer *big.Rat) {
		c.add(oge12Kind, "formulas", i, "", answer.RatString(), taskDetails{Prompt: prompt, Hint: hint})
	}
	wells := []struct{ a, b, n int }{{6000, 4100, 5}, {4000, 2500, 7}, {8000, 3200, 6}}
	for i, w := range wells {
		add(i,
			fmt.Sprintf("В фирме «Родник» стоимость (в рублях) колодца из железобетонных колец рассчитывается по формуле C = %d + %dn, где n — число колец, установленных при рытье колодца. Пользуясь этой формулой, рассчитайте стоимость колодца из %d колец.", w.a, w.b, w.n),
			"В формулу C = a + bn подставляется число колец n, затем результат складывается с фиксированной частью a.",
			big.NewRat(int64(w.a+w.b*w.n), 1))
	}
	wellBack := []struct{ a, b, n int }{{4000, 2300, 6}, {6000, 2700, 5}, {8000, 2100, 8}}
	for j, w := range wellBack {
		add(j+3,
			fmt.Sprintf("Стоимость (в рублях) колодца из железобетонных колец рассчитывается по формуле C = %d + %dn, где n — число колец, установленных при рытье колодца. Стоимость колодца составила %d рублей. Сколько колец установили при рытье колодца?", w.a, w.b, w.a+w.b*w.n),
			"Выразите неизвестное из формулы: n = (C − a) / b, и проверьте деление.",
			big.NewRat(int64(w.n), 1))
	}
	volumes := []string{"0,7", "0,4", "1,1"}
	for j, text := range volumes {
		tenths := int(text[0]-'0')*10 + int(text[2]-'0')
		add(j+6,
			fmt.Sprintf("Сила Архимеда, выталкивающая на поверхность погружённое в воду тело, вычисляется по формуле F = ρgV, где ρ = 1000 кг/м³ — плотность воды, g = 9,8 м/с² — ускорение свободного падения, а V — объём тела в кубических метрах. Сила F измеряется в ньютонах. Найдите силу Архимеда, действующую на погружённое в воду тело объёмом %s куб. м. Ответ дайте в ньютонах.", text),
			"Перемножьте три числа: плотность ρ, ускорение g и объём тела V.",
			big.NewRat(int64(980*tenths), 1))
	}
	kinetic := []struct{ m, v int }{{2800, 15}, {1600, 20}, {4500, 10}}
	for j, k := range kinetic {
		add(j+9,
			fmt.Sprintf("Кинетическая энергия тела массой m кг, движущегося со скоростью v м/с, вычисляется по формуле E = mv²/2 и измеряется в джоулях. Найдите кинетическую энергию автомобиля массой %d кг, движущегося со скоростью %d м/с. Ответ дайте в килоджоулях.", k.m, k.v),
			"Подставьте массу и скорость в формулу E = mv²/2, затем переведите джоули в килоджоули.",
			big.NewRat(int64(k.m*k.v*k.v), 2000))
	}
	speedBack := []struct{ m, e, v int }{{2800, 315, 15}, {1600, 320, 20}, {5000, 90, 6}}
	for j, s := range speedBack {
		add(j+12,
			fmt.Sprintf("Кинетическая энергия тела массой m кг, движущегося со скоростью v м/с, вычисляется по формуле E = mv²/2 и измеряется в джоулях. Известно, что автомобиль массой %d кг обладает кинетической энергией %d тысяч джоулей. Найдите скорость этого автомобиля в метрах в секунду.", s.m, s.e),
			"Сначала переведите энергию из килоджоулей в джоули, затем v = √(2E/m) — извлеките квадратный корень.",
			big.NewRat(int64(s.v), 1))
	}
	toFahrenheit := []int{88, 111, 133}
	for j, celsius := range toFahrenheit {
		add(j+15,
			fmt.Sprintf("Чтобы перевести значение температуры по шкале Цельсия (t °C) в шкалу Фаренгейта (t °F), пользуются формулой F = 1,8C + 32, где C — градусы Цельсия, F — градусы Фаренгейта. Какая температура по шкале Фаренгейта соответствует %d °C по шкале Цельсия?", celsius),
			"Подставьте градусы Цельсия в формулу F = 1,8C + 32.",
			big.NewRat(int64(9*celsius+160), 5))
	}
	toCelsius := []int{5, 14, 50}
	for j, fahrenheit := range toCelsius {
		add(j+18,
			fmt.Sprintf("Чтобы перевести значение температуры по шкале Цельсия (t °C) в шкалу Фаренгейта (t °F), пользуются формулой F = 1,8C + 32, где C — градусы Цельсия, F — градусы Фаренгейта. Какая температура по шкале Цельсия соответствует %d °F по шкале Фаренгейта?", fahrenheit),
			"Выразите градусы Цельсия: C = (F − 32) / 1,8.",
			big.NewRat(int64(5*(fahrenheit-32)), 9))
	}
	sines := []struct{ s, d1, d2 int }{{21, 7, 15}, {16, 8, 10}, {20, 8, 10}}
	for j, v := range sines {
		add(j+21,
			fmt.Sprintf("Площадь любого выпуклого четырёхугольника можно вычислить по формуле S = ½ d₁d₂ sin α, где d₁, d₂ — длины его диагоналей, а α — угол между ними. Вычислите sin α, если S = %d, d₁ = %d, d₂ = %d.", v.s, v.d1, v.d2),
			"Выразите синус угла: sin α = 2S / (d₁d₂).",
			big.NewRat(int64(2*v.s), int64(v.d1*v.d2)))
	}
	kerosene := []int{6, 9, 12}
	for j, volume := range kerosene {
		add(j+24,
			fmt.Sprintf("Масса керосина в канистре рассчитывается по формуле m = ρV, где ρ = 0,8 кг/л — плотность керосина, а V — объём керосина в литрах. Найдите массу керосина в канистре объёмом %d л. Ответ дайте в килограммах.", volume),
			"Перемножьте плотность и объём: m = ρV.",
			big.NewRat(int64(4*volume), 5))
	}
	currents := []int{3, 7, 12}
	for j, current := range currents {
		add(j+27,
			fmt.Sprintf("Электрическая мощность постоянного тока вычисляется по формуле P = UI, где U — напряжение в вольтах, I — сила тока в амперах. Найдите мощность электроплиты, если напряжение в сети 220 В, а сила тока %d А. Ответ дайте в ваттах.", current),
			"Перемножьте напряжение и силу тока: P = UI.",
			big.NewRat(int64(220*current), 1))
	}
}

func rightRay(bound int, closed bool) string {
	bracket := "("
	if closed {
		bracket = "["
	}
	return fmt.Sprintf("%s%d; +\\infty)", bracket, bound)
}

func leftRay(bound int, closed bool) string {
	bracket := ")"
	if closed {
		bracket = "]"
	}
	return fmt.Sprintf("(-\\infty; %d%s", bound, bracket)
}

func midSegment(a, b int, aClosed, bClosed bool) string {
	left, right := "(", ")"
	if aClosed {
		left = "["
	}
	if bClosed {
		right = "]"
	}
	return fmt.Sprintf("%s%d; %d%s", left, a, b, right)
}

func signedTerm(coef int, suffix string) string {
	if coef == 0 {
		return ""
	}
	sign := " + "
	if coef < 0 {
		sign = " − "
	}
	if suffix == "x" && abs(coef) == 1 {
		return sign + "x"
	}
	return fmt.Sprintf("%s%d%s", sign, abs(coef), suffix)
}

func (c *practiceCatalog) inequalities() {
	signs := []string{"<", ">", "≥", "≤"}
	for i := range 12 {
		b := 3 + i%3
		e := 1 + i%2
		p := (i*5)%9 - 4
		a := 5 + i%4
		shift := 1 + i%4
		d := a + b*shift + p*(e-b)
		w := p + [4]int{1, -1, 2, -2}[i%4]
		right := signs[i%4] == "<" || signs[i%4] == "≥"
		closed := signs[i%4] == "≥" || signs[i%4] == "≤"
		correct, opposite := leftRay(p, closed), rightRay(p, closed)
		toggle, wrongBound := leftRay(p, !closed), leftRay(w, closed)
		if right {
			correct, opposite = rightRay(p, closed), leftRay(p, closed)
			toggle, wrongBound = rightRay(p, !closed), rightRay(w, closed)
		}
		choices, answer := options(i, correct, opposite, toggle, wrongBound)
		rightX := "x"
		if e != 1 {
			rightX = fmt.Sprintf("%dx", e)
		}
		expression := fmt.Sprintf("%d-%d(x-%d)-(%d-%s)=0", a, b, shift, d, rightX)
		c.add(oge13Kind, "systems", i, expression, answer, taskDetails{
			Prompt: fmt.Sprintf("Решите неравенство %d − %d(x − %d) %s %d − %s. В ответе укажите номер правильного варианта.", a, b, shift, signs[i%4], d, rightX),
			Choices: choices,
			Hint: "Проверьте перенос слагаемых и знак неравенства: при делении обеих частей на отрицательное число знак меняется на противоположный.",
		})
	}

	pairs := [][2]int{{-3, 1}, {-2, 2}, {-4, 1}, {-1, 3}, {-3, 2}, {-2, 4}, {-4, 2}, {-1, 2}, {-3, 3}, {-2, 3}, {-4, 3}, {-5, 2}}
	for i, pair := range pairs {
		r1, r2 := pair[0], pair[1]
		middle, constant := -(r1 + r2), r1*r2
		expression := "x^{2}"
		if middle != 0 {
			expression += fmt.Sprintf("%+dx", middle)
		}
		if constant != 0 {
			expression += fmt.Sprintf("%+d", constant)
		}
		sign := signs[i%4]
		plain := "x²" + signedTerm(middle, "x") + signedTerm(constant, "")
		variants := [4]string{
			unionChoice(r1, r2, true, true),
			unionChoice(r1, r2, false, false),
			midSegment(r1, r2, true, true),
			midSegment(r1, r2, false, false),
		}
		distractors := make([]string, 0, 3)
		for j, variant := range variants {
			if j != i%4 {
				distractors = append(distractors, variant)
			}
		}
		strictness := "нестрогий — концы промежутков входят в ответ"
		if sign == ">" || sign == "<" {
			strictness = "строгий — концы промежутков выколоты, в ответ не входят"
		}
		choices, answer := options(i, variants[i%4], distractors[0], distractors[1], distractors[2])
		c.add(oge13Kind, "systems", i+12, expression+"=0", answer, taskDetails{
			Prompt:  fmt.Sprintf("Решите неравенство %s %s 0. В ответе укажите номер правильного варианта.", plain, sign),
			Choices: choices,
			Hint: fmt.Sprintf("Найдите корни трёхчлена и расставьте знаки методом интервалов. Знак %s: %s.", sign, strictness),
		})
	}

	systemPairs := [][2]int{{1, 3}, {1, 4}, {1, 5}, {2, 5}, {2, 6}, {2, 7}, {3, 6}, {3, 7}, {3, 8}, {4, 7}, {4, 8}, {4, 9}}
	for i, pair := range systemPairs {
		a, b := pair[0], pair[1]
		leftSign, rightSign := "≥", "≤"
		switch i % 4 {
		case 1:
			leftSign, rightSign = ">", "<"
		case 2:
			leftSign, rightSign = "≥", "<"
		case 3:
			leftSign, rightSign = ">", "≤"
		}
		variants := [4]string{
			midSegment(a, b, true, true),
			midSegment(a, b, false, false),
			midSegment(a, b, true, false),
			midSegment(a, b, false, true),
		}
		distractors := make([]string, 0, 3)
		for j, variant := range variants {
			if j != i%4 {
				distractors = append(distractors, variant)
			}
		}
		choices, answer := options(i, variants[i%4], distractors[0], distractors[1], distractors[2])
		expression := fmt.Sprintf("x%s%d;x%s%d", leftSign, a, rightSign, b)
		c.add(oge13Kind, "systems", i+24, expression, answer, taskDetails{
			Prompt:  fmt.Sprintf("Решите систему неравенств x − %d %s 0 и %d − x %s 0. В ответе укажите номер правильного варианта.", a, leftSign, b, rightSign),
			Choices: choices,
			Hint: "Проверьте решение каждого неравенства по отдельности и пересечение полученных промежутков.",
		})
	}
}

func unionChoice(r1, r2 int, closedLo, closedHi bool) string {
	return leftRay(r1, closedLo) + " \\cup " + rightRay(r2, closedHi)
}

func (c *practiceCatalog) progressions() {
	rooms := []string{"амфитеатре", "кинозале", "концертном зале", "театре", "зале", "лектории"}
	terms := []struct{ n, a, d, k int }{{10, 25, 3, 8}, {14, 20, 3, 10}, {12, 15, 4, 7}, {9, 30, 2, 5}, {15, 18, 2, 9}, {11, 22, 3, 6}}
	for i, t := range terms {
		c.add(oge14Kind, "progressions", i, "", strconv.Itoa(t.a+(t.k-1)*t.d), taskDetails{
			Prompt: fmt.Sprintf("В %s %d рядов. В первом ряду %d мест, а в каждом следующем на %d мест больше, чем в предыдущем. Сколько мест в %d-м ряду?", rooms[i], t.n, t.a, t.d, t.k),
			Hint: "Места в рядах образуют арифметическую прогрессию. Проверьте первый член и разность: aₖ = a₁ + (k − 1)d.",
		})
	}
	sums := []struct{ n, a, d int }{{13, 17, 2}, {10, 14, 3}, {12, 20, 2}, {15, 16, 2}, {20, 12, 3}, {9, 24, 4}}
	for j, t := range sums {
		total := t.n * (2*t.a + (t.n-1)*t.d) / 2
		c.add(oge14Kind, "progressions", j+6, "", strconv.Itoa(total), taskDetails{
			Prompt: fmt.Sprintf("В %s %d рядов. В первом ряду %d мест, а в каждом следующем на %d мест больше, чем в предыдущем. Сколько всего мест в %s?", rooms[j], t.n, t.a, t.d, rooms[j]),
			Hint: "Места в рядах образуют арифметическую прогрессию. Проверьте сумму: Sₙ = (2a₁ + d(n − 1)) · n / 2.",
		})
	}
	decay := []struct{ halfLife, m0, steps int }{{7, 640, 6}, {5, 320, 4}, {6, 160, 5}, {8, 1280, 3}, {9, 640, 4}, {10, 2560, 2}}
	for j, t := range decay {
		c.add(oge14Kind, "progressions", j+12, "", strconv.Itoa(t.m0>>(t.steps)), taskDetails{
			Prompt: fmt.Sprintf("В ходе распада радиоактивного изотопа его масса уменьшается вдвое каждые %d минут. В начальный момент масса изотопа составляла %d мг. Найдите массу изотопа через %d минут. Ответ дайте в миллиграммах.", t.halfLife, t.m0, t.halfLife*t.steps),
			Hint: "Масса изотопа образует геометрическую прогрессию с q = ½. Проверьте число периодов полураспада и степень: bₖ = b₁ · (½)^(k−1).",
		})
	}
	growth := []struct{ factor, m0, minutes int }{{3, 13, 90}, {2, 7, 120}, {4, 5, 60}, {3, 4, 120}, {2, 15, 90}, {5, 3, 60}}
	for j, t := range growth {
		answer := t.m0
		for step := 0; step < t.minutes/30; step++ {
			answer *= t.factor
		}
		c.add(oge14Kind, "progressions", j+18, "", strconv.Itoa(answer), taskDetails{
			Prompt: fmt.Sprintf("В ходе биологического эксперимента в чашку Петри с питательной средой поместили колонию микроорганизмов массой %d мг. За каждые 30 минут масса колонии увеличивается в %d раза. Найдите массу колонии микроорганизмов через %d минут после начала эксперимента. Ответ дайте в миллиграммах.", t.m0, t.factor, t.minutes),
			Hint: "Масса колонии образует геометрическую прогрессию. Проверьте, сколько раз по 30 минут прошло, и степень q: bₖ = b₁ · q^(k−1).",
		})
	}
	betaDecay := []struct{ halfLife, m0, steps int }{{8, 160, 4}, {7, 320, 5}, {6, 640, 6}, {10, 1280, 5}}
	for j, t := range betaDecay {
		remaining := t.m0 >> t.steps
		c.add(oge14Kind, "progressions", j+24, "", strconv.Itoa(t.m0-remaining), taskDetails{
			Prompt: fmt.Sprintf("В ходе бета-распада радиоактивного изотопа А каждые %d минут половина его атомов без потери массы преобразуется в атомы стабильного изотопа Б. В начальный момент масса изотопа А составляла %d мг. Найдите массу образовавшегося изотопа Б через %d минут. Ответ дайте в миллиграммах.", t.halfLife, t.m0, t.halfLife*t.steps),
			Hint: "Масса изотопа Б равна начальной массе минус остаток изотопа А.",
		})
	}
	deposits := []int{20000, 50000}
	for j, deposit := range deposits {
		c.add(oge14Kind, "progressions", j+28, "", strconv.Itoa(deposit*121/100), taskDetails{
			Prompt: fmt.Sprintf("Вклад в размере %d рублей положили в банк под 10%% годовых. Какая сумма окажется на счёте через 2 года? Ответ дайте в рублях.", deposit),
			Hint: "Сумма вклада образует геометрическую прогрессию с q = 1,1: через 2 года ищется b₃ = b₁ · q².",
		})
	}
}

// choiceExtras appends new-style choice tasks for assignment 7. The answer
// stays a single option number, but the formulations differ from the
// original generators so the section no longer reads as one template.
func (c *practiceCatalog) choiceExtras() {
	c.solutionChoices()
	c.statementChoices()
	c.comparisonExtras()
	c.numberLineExtras()
}

// solutionChoices: "Which number is (not) a solution of x < m?" The equation
// field keeps a machine-checkable form like "x<2,5".
func (c *practiceCatalog) solutionChoices() {
	signs := []string{"<", "≤", ">", "≥"}
	for i := range 30 {
		m := i/2 - 8
		sign := signs[i%4]
		negated := i >= 15
		offset := i % 4
		q := func(n int) string { return decimal(big.NewRat(int64(n), 4)) }
		mText := decimal(big.NewRat(int64(m), 1))
		var correct string
		var wrong []string
		if !negated {
			switch sign {
			case "<":
				correct, wrong = q(4*m-4-offset), []string{q(4 * m), q(4*m + 2), q(4*m + 8)}
			case "≤":
				correct, wrong = q(4*m-offset), []string{q(4*m + 3), q(4*m + 4), q(4*m + 10)}
			case ">":
				correct, wrong = q(4*m+4+offset), []string{q(4 * m), q(4*m - 2), q(4*m - 8)}
			default:
				correct, wrong = q(4*m+offset), []string{q(4*m - 4), q(4*m - 3), q(4*m - 10)}
			}
		} else {
			switch sign {
			case "<":
				correct, wrong = q(4*m+4+i%3), []string{q(4*m - 6), q(4*m - 1), q(4*m - 11)}
			case "≤":
				correct, wrong = q(4*m+4+i%3), []string{q(4*m - 2), q(4*m - 5), q(4*m - 9)}
			case ">":
				correct, wrong = q(4*m-4-i%3), []string{q(4*m + 1), q(4*m + 6), q(4*m + 11)}
			default:
				correct, wrong = q(4*m-4-i%3), []string{q(4*m + 2), q(4*m + 5), q(4*m + 9)}
			}
		}
		choices, answer := options(i, correct, wrong[0], wrong[1], wrong[2])
		negation := ""
		if negated {
			negation = "НЕ "
		}
		c.add(oge7Kind, "inequalities", i, "x"+sign+mText, answer, taskDetails{
			Prompt:  fmt.Sprintf("Какое из чисел %sявляется решением неравенства x %s %s?", negation, sign, mText),
			Choices: choices,
		})
	}
}

// statementChoices: numbers a and b are marked on an axis; exactly one of
// the four statements about them is true for the shown positions.
func (c *practiceCatalog) statementChoices() {
	templates := []string{"a+b>0", "a+b<0", `a\cdot b>0`, `a\cdot b<0`, "a>0", "b<0", "a-b<0", "b-a>0"}
	pos := []int{-7, -6, -5, -3, -2, -1, 1, 2, 3, 5, 6, 7}
	pairs := make([][2]int, 0, 30)
	for dist := 1; len(pairs) < 30 && dist < len(pos); dist++ {
		for j := 0; len(pairs) < 30 && j+dist < len(pos); j++ {
			pairs = append(pairs, [2]int{pos[j], pos[j+dist]})
		}
	}
	for i, pair := range pairs {
		a, b := pair[0], pair[1]
		va := decimal(big.NewRat(int64(a), 4))
		vb := decimal(big.NewRat(int64(b), 4))
		trueOptions, falseOptions := make([]string, 0, len(templates)), make([]string, 0, len(templates))
		for _, template := range templates {
			statement := strings.ReplaceAll(strings.ReplaceAll(template, "a", "("+va+")"), "b", "("+vb+")")
			if numericComparison(statement, statement).Status == "correct" {
				trueOptions = append(trueOptions, template)
			} else {
				falseOptions = append(falseOptions, template)
			}
		}
		correct := trueOptions[i%len(trueOptions)]
		distractors := make([]string, 0, 3)
		for j := range 3 {
			distractors = append(distractors, falseOptions[(i+j*2)%len(falseOptions)])
		}
		choices, answer := options(i, correct, distractors[0], distractors[1], distractors[2])
		c.add(oge7Kind, "inequalities", i+30, "", answer, taskDetails{
			Prompt: "На координатной прямой отмечены числа a и b. Какое утверждение о них верно?",
			Choices: choices,
			Figure: &taskFigure{Kind: "axis", Ticks: []int{-8, -4, 0, 4, 8}, Points: []axisPoint{{"a", a}, {"b", b}}},
		})
	}
}

func fracFormula(r *big.Rat) string {
	return fmt.Sprintf(`\frac{%d}{%d}`, r.Num().Int64(), r.Denom().Int64())
}

// comparisonExtras: new templates for the comparison topic — largest of
// mixed representations, between two bounds, ascending chains.
func (c *practiceCatalog) comparisonExtras() {
	small := []*big.Rat{big.NewRat(3, 2), big.NewRat(5, 4), big.NewRat(7, 5), big.NewRat(9, 5), big.NewRat(11, 10),
		big.NewRat(13, 10), big.NewRat(7, 4), big.NewRat(17, 10), big.NewRat(19, 10), big.NewRat(21, 20),
		big.NewRat(23, 20), big.NewRat(9, 10), big.NewRat(4, 5), big.NewRat(29, 20)}
	bigPool := []*big.Rat{big.NewRat(47, 20), big.NewRat(5, 2), big.NewRat(11, 4), big.NewRat(13, 5),
		big.NewRat(21, 8), big.NewRat(27, 10), big.NewRat(14, 5), big.NewRat(23, 8), big.NewRat(57, 20), big.NewRat(29, 10)}
	format := func(r *big.Rat, asFrac bool) string {
		if asFrac {
			return fracFormula(r)
		}
		return decimal(r)
	}
	for i := range 10 {
		correct := bigPool[i]
		choices, answer := options(i, format(correct, i%2 == 0),
			format(small[i%len(small)], i%2 == 1),
			format(small[(i+3)%len(small)], i%2 == 0),
			format(small[(i+7)%len(small)], i%2 == 1))
		c.add(oge7Kind, "comparison", i, "", answer, taskDetails{
			Prompt:  "Какое из чисел наибольшее?",
			Choices: choices,
		})
	}
	for i := range 10 {
		lo := big.NewRat(int64(2*i-9), 2)
		gap := big.NewRat(int64(2+i%3), 2)
		hi := new(big.Rat).Add(lo, gap)
		inside := new(big.Rat).Add(lo, new(big.Rat).Mul(gap, big.NewRat(int64(1+i%3), 4)))
		out1 := new(big.Rat).Sub(lo, big.NewRat(int64(1+i%3), 4))
		out2 := new(big.Rat).Add(hi, big.NewRat(int64(1+(i*2)%3), 4))
		out3 := new(big.Rat).Sub(lo, big.NewRat(int64(5+(i*3)%4), 4))
		choices, answer := options(i, decimal(inside), decimal(out1), decimal(out2), decimal(out3))
		c.add(oge7Kind, "comparison", i+10, decimal(lo)+"<x<"+decimal(hi), answer, taskDetails{
			Prompt:  fmt.Sprintf("Какое из чисел расположено между числами %s и %s?", decimal(lo), decimal(hi)),
			Choices: choices,
		})
	}
	lows := []*big.Rat{big.NewRat(3, 10), big.NewRat(7, 20), big.NewRat(2, 5), big.NewRat(9, 20), big.NewRat(1, 2)}
	mids := []*big.Rat{big.NewRat(3, 5), big.NewRat(5, 8), big.NewRat(13, 20), big.NewRat(7, 10), big.NewRat(3, 4)}
	highs := []*big.Rat{big.NewRat(4, 5), big.NewRat(17, 20), big.NewRat(9, 10), big.NewRat(19, 20), big.NewRat(1, 1)}
	perms := [][3]int{{0, 2, 1}, {1, 0, 2}, {1, 2, 0}, {2, 0, 1}, {2, 1, 0}}
	for i := range 10 {
		values := []*big.Rat{lows[i%len(lows)], mids[(i+1)%len(mids)], highs[(i+2)%len(highs)]}
		chain := func(order [3]int) string {
			return fmt.Sprintf("%s < %s < %s", format(values[order[0]], (i+order[0])%2 == 0),
				format(values[order[1]], (i+order[1])%2 == 0), format(values[order[2]], (i+order[2])%2 == 0))
		}
		distractors := make([]string, 0, 3)
		for j := range 3 {
			distractors = append(distractors, chain(perms[(i+j)%len(perms)]))
		}
		choices, answer := options(i, chain([3]int{0, 1, 2}), distractors[0], distractors[1], distractors[2])
		c.add(oge7Kind, "comparison", i+20, "", answer, taskDetails{
			Prompt:  "Какая из записей даёт числа в порядке возрастания?",
			Choices: choices,
		})
	}
}

// numberLineExtras: closest to zero, distance between points and the
// leftmost point on the axis.
func (c *practiceCatalog) numberLineExtras() {
	ticks := []int{-8, -4, 0, 4, 8}
	labels := []string{"A", "B", "C", "D"}
	absPool := []int{1, 2, 3, 5, 6, 7}
	for i := range 10 {
		ats := make([]int, 4)
		for j := range ats {
			value := absPool[(i+j)%len(absPool)]
			if (i/2+j)%2 == 0 {
				value = -value
			}
			ats[j] = value
		}
		sortInts(ats)
		points := make([]axisPoint, 4)
		for j := range ats {
			points[j] = axisPoint{labels[j], ats[j]}
		}
		correct := 0
		for j := range ats {
			if abs(ats[j]) < abs(ats[correct]) {
				correct = j
			}
		}
		c.add(oge7Kind, "number-line", i, "", strconv.Itoa(correct+1), taskDetails{
			Prompt:  "На координатной прямой отмечены точки. Какая из точек ближе всего к началу координат?",
			Choices: append([]string{}, labels...),
			Figure:  &taskFigure{Kind: "axis", Ticks: ticks, Points: points},
		})
	}
	for i := range 10 {
		ats := make([]int, 4)
		used := make(map[int]bool, 4)
		for j := range ats {
			value := -8 + (i*3+j*5)%17
			for used[value] || value == 0 {
				value++
			}
			used[value] = true
			ats[j] = value
		}
		sortInts(ats)
		points := make([]axisPoint, 4)
		for j := range ats {
			points[j] = axisPoint{labels[j], ats[j]}
		}
		c.add(oge7Kind, "number-line", i+10, "", "1", taskDetails{
			Prompt:  "На координатной прямой отмечены точки. Какая из точек имеет наименьшую координату?",
			Choices: append([]string{}, labels...),
			Figure:  &taskFigure{Kind: "axis", Ticks: ticks, Points: points},
		})
	}
	starts := []int{-8, -6, -4, -2, -7, -5, -2, 1, -3, 2}
	for i, a := range starts {
		span := 3 + i%4
		b := a + span
		choices, answer := options(i,
			decimal(big.NewRat(int64(span), 4)),
			decimal(big.NewRat(int64(span-1), 4)),
			decimal(big.NewRat(int64(span+1), 4)),
			decimal(big.NewRat(int64(span+2), 4)))
		c.add(oge7Kind, "number-line", i+20, "", answer, taskDetails{
			Prompt:  "На координатной прямой отмечены точки A и B. Расстояние между точками A и B равно…",
			Choices: choices,
			Figure:  &taskFigure{Kind: "axis", Ticks: ticks, Points: []axisPoint{{"A", a}, {"B", b}}},
		})
	}
}

func sortInts(values []int) {
	for i := 1; i < len(values); i++ {
		for j := i; j > 0 && values[j-1] > values[j]; j-- {
			values[j-1], values[j] = values[j], values[j-1]
		}
	}
}

// probabilityExtras appends new-style tasks for assignment 10.
func (c *practiceCatalog) probabilityExtras() {
	c.vennExtras()
	c.fractionTrees()
	c.classicExtras()
	c.theoremExtras()
}

func (c *practiceCatalog) vennExtras() {
	for i := range 10 {
		a, both, b := 10+i*2, 6+i%10, 14+i*3
		other := 100 - a - both - b
		c.probability("diagrams", i,
			"Области диаграммы показывают число равновозможных исходов. Найдите вероятность того, что не произойдёт ни одно из событий A и B.",
			other, 100, &taskFigure{Kind: "venn", Values: []string{strconv.Itoa(a), strconv.Itoa(both), strconv.Itoa(b), strconv.Itoa(other)}})
	}
	for i := range 10 {
		a, both, b := 8+i*2, 12+i%8, 16+i*3
		other := 100 - a - both - b
		c.probability("diagrams", i+10,
			"Области диаграммы показывают число равновозможных исходов. Найдите вероятность того, что произойдёт событие B, но не произойдёт событие A.",
			b, 100, &taskFigure{Kind: "venn", Values: []string{strconv.Itoa(a), strconv.Itoa(both), strconv.Itoa(b), strconv.Itoa(other)}})
	}
}

// fractionTrees: two draws without replacement; the tree branches carry
// plain a/b probability labels.
func (c *practiceCatalog) fractionTrees() {
	urns := []struct {
		n, red int
		event  string
	}{
		{5, 2, "rr"}, {5, 2, "bb"}, {5, 2, "diff"},
		{5, 3, "rr"}, {5, 3, "bb"}, {5, 3, "diff"},
		{5, 4, "rr"}, {5, 4, "diff"},
		{4, 3, "rr"}, {4, 3, "diff"},
	}
	for i, urn := range urns {
		blue := urn.n - urn.red
		numerator := 0
		switch urn.event {
		case "rr":
			numerator = urn.red * (urn.red - 1)
		case "bb":
			numerator = blue * (blue - 1)
		default:
			numerator = 2 * urn.red * blue
		}
		denominator := urn.n * (urn.n - 1)
		answer := big.NewRat(int64(numerator), int64(denominator)).RatString()
		label := func(a, b int) string { return fmt.Sprintf("%d/%d", a, b) }
		figure := &taskFigure{Kind: "tree", Values: []string{
			label(urn.red, urn.n), label(blue, urn.n),
			label(urn.red-1, urn.n-1), label(blue, urn.n-1),
			label(urn.red, urn.n-1), label(blue-1, urn.n-1),
		}}
		var question string
		switch urn.event {
		case "rr":
			question = "Найдите вероятность того, что оба раза вынут красный шар."
		case "bb":
			question = "Найдите вероятность того, что оба раза вынут синий шар."
		default:
			question = "Найдите вероятность того, что шары окажутся разных цветов."
		}
		prompt := fmt.Sprintf("В урне %d красных и %d синих шара. Наугад достают по очереди два шара, не возвращая их в урну. "+
			"Событием A считается «вынут красный шар», событием B — «вынут синий шар». Дерево показывает вероятности переходов. %s",
			urn.red, blue, question)
		c.add(oge10Kind, "diagrams", i+20, "", answer, taskDetails{Prompt: prompt, Figure: figure})
	}
}

func (c *practiceCatalog) classicExtras() {
	totals := []int{25, 40, 50, 100}
	prompts := []string{
		"В корзине %d мячей, из них %d красных. Наугад берут один мяч. Найдите вероятность того, что он не красный.",
		"В лотерее %d билетов, из них %d выигрышных. Найдите вероятность того, что случайно купленный билет не выиграет.",
		"На полке %d сувениров, из них %d расписных. Найдите вероятность того, что случайно взятый сувенир окажется расписным.",
		"В классе %d учеников, из них %d сдали экзамен на «отлично». Найдите вероятность того, что случайно выбранный ученик не сдал на «отлично».",
	}
	for i := range 12 {
		total := totals[i%len(totals)]
		marked := [3]int{4, 7, 10}[i/4] + i%4
		promptIdx := (i + i/4) % len(prompts)
		favorable := marked
		if promptIdx != 2 {
			favorable = total - marked
		}
		c.probability("probability", i, fmt.Sprintf(prompts[promptIdx], total, marked), favorable, total, nil)
	}
	spinners := []struct {
		prompt string
		num    int
	}{
		{"Рулетка разделена на 8 равных секторов, пронумерованных от 1 до 8. Стрелка случайно останавливается на одном из секторов. Найдите вероятность того, что стрелка укажет на сектор с чётным номером.", 4},
		{"Рулетка разделена на 8 равных секторов, пронумерованных от 1 до 8. Стрелка случайно останавливается на одном из секторов. Найдите вероятность того, что стрелка укажет на сектор с номером, большим четырёх.", 4},
		{"Рулетка разделена на 8 равных секторов, пронумерованных от 1 до 8. Стрелка случайно останавливается на одном из секторов. Найдите вероятность того, что стрелка укажет не на первый сектор.", 7},
		{"Рулетка разделена на 8 равных секторов, пронумерованных от 1 до 8. Стрелка случайно останавливается на одном из секторов. Найдите вероятность того, что стрелка укажет на сектор с номером, кратным трём.", 2},
		{"Рулетка разделена на 8 равных секторов, пронумерованных от 1 до 8. Стрелка случайно останавливается на одном из секторов. Найдите вероятность того, что стрелка укажет на сектор с простым номером.", 4},
		{"Рулетка разделена на 8 равных секторов, пронумерованных от 1 до 8. Стрелка случайно останавливается на одном из секторов. Найдите вероятность того, что стрелка укажет на сектор с номером, не большим двух.", 2},
	}
	for i, spinner := range spinners {
		c.probability("probability", i+12, spinner.prompt, spinner.num, 8, nil)
	}
	coins := []struct {
		prompt string
		num    int
	}{
		{"Монету бросают дважды. Найдите вероятность того, что оба раза выпадет орёл.", 1},
		{"Монету бросают дважды. Найдите вероятность того, что орёл выпадет хотя бы один раз.", 3},
		{"Монету бросают дважды. Найдите вероятность того, что орёл выпадет ровно один раз.", 2},
		{"Монету бросают дважды. Найдите вероятность того, что решка не выпадет ни разу.", 1},
		{"Монету бросают дважды. Найдите вероятность того, что результаты бросков различны.", 2},
		{"Монету бросают дважды. Найдите вероятность того, что решка выпадет ровно два раза.", 1},
	}
	for i, coin := range coins {
		c.probability("probability", i+18, coin.prompt, coin.num, 4, nil)
	}
	groups := []struct{ boys, girls int }{
		{12, 8}, {9, 11}, {15, 5}, {7, 13}, {10, 10}, {14, 6}, {11, 9}, {8, 12}, {16, 4}, {5, 15}, {13, 7}, {6, 14},
	}
	for i, group := range groups {
		total := group.boys + group.girls
		if i%2 == 0 {
			c.probability("probability", i+24,
				fmt.Sprintf("В группе %d мальчиков и %d девочек. Наугад выбирают одного ученика. Найдите вероятность того, что это девочка.", group.boys, group.girls),
				group.girls, total, nil)
		} else {
			c.probability("probability", i+24,
				fmt.Sprintf("В группе %d мальчиков и %d девочек. Наугад выбирают одного ученика. Найдите вероятность того, что это не мальчик.", group.boys, group.girls),
				group.girls, total, nil)
		}
	}
}

func (c *practiceCatalog) theoremExtras() {
	for i := range 6 {
		p := 5 + i*3
		pText := decimal(big.NewRat(int64(p), 100))
		c.probability("theorems", i,
			fmt.Sprintf("Вероятность события A равна %s. Найдите вероятность противоположного события.", pText),
			100-p, 100, nil)
	}
	pairs := [][2]int{{10, 20}, {15, 25}, {20, 30}, {5, 35}, {25, 15}, {30, 10}}
	for i, pair := range pairs {
		pText := decimal(big.NewRat(int64(pair[0]), 100))
		qText := decimal(big.NewRat(int64(pair[1]), 100))
		c.probability("theorems", i+6,
			fmt.Sprintf("Вероятности двух независимых событий равны %s и %s. Найдите вероятность того, что произойдёт хотя бы одно из этих событий.", pText, qText),
			10000-(100-pair[0])*(100-pair[1]), 10000, nil)
	}
	for i := range 6 {
		values := make([]int, 5)
		sum := 0
		for j := range values {
			values[j] = 2 + (i*5+j*3)%11
			sum += values[j]
		}
		c.probability("theorems", i+12, "Найдите среднее арифметическое ряда чисел: "+intList(values)+".", sum, 5, nil)
	}
	for i := range 3 {
		values := make([]int, 7)
		for j := range values {
			values[j] = 2 + (i*7+j*5)%11
		}
		sorted := append([]int{}, values...)
		sortInts(sorted)
		c.probability("theorems", i+18, "Найдите медиану ряда чисел: "+intList(values)+".", sorted[3], 1, nil)
	}
	for i := range 3 {
		values := make([]int, 6)
		for j := range values {
			values[j] = 2 + (i*9+j*4)%11
		}
		sorted := append([]int{}, values...)
		sortInts(sorted)
		c.probability("theorems", i+21, "Найдите размах ряда чисел: "+intList(values)+".", sorted[5]-sorted[0], 1, nil)
	}
}

func intList(values []int) string {
	parts := make([]string, len(values))
	for i, value := range values {
		parts[i] = strconv.Itoa(value)
	}
	return strings.Join(parts, ", ")
}

// terminating reports whether r has a finite decimal form (the reduced
// denominator has only factors 2 and 5), so that students can answer with
// a plain decimal number.
func terminating(r *big.Rat) bool {
	den := new(big.Int).Abs(new(big.Int).Set(r.Denom()))
	for _, factor := range []int64{2, 5} {
		for den.Sign() > 0 && new(big.Int).Mod(den, big.NewInt(factor)).Sign() == 0 {
			den.Quo(den, big.NewInt(factor))
		}
	}
	return den.Cmp(big.NewInt(1)) == 0
}

func quadShiftFormula(shift int) string {
	if shift < 0 {
		return fmt.Sprintf("y = x^{2} - %d", -shift)
	}
	return fmt.Sprintf("y = x^{2} + %d", shift)
}

func quadHorizFormula(shift int) string {
	if shift < 0 {
		return fmt.Sprintf("y = (x + %d)^{2}", -shift)
	}
	return fmt.Sprintf("y = (x - %d)^{2}", shift)
}

func quadReflectFormula(shift int) string {
	base := "y = -x^{2}"
	if shift > 0 {
		return base + fmt.Sprintf(" + %d", shift)
	}
	if shift < 0 {
		return base + fmt.Sprintf(" - %d", -shift)
	}
	return base
}

func stretchFormula(a float64) string {
	switch a {
	case 2:
		return "y = 2x^{2}"
	case -2:
		return "y = -2x^{2}"
	case 3:
		return "y = 3x^{2}"
	case -3:
		return "y = -3x^{2}"
	case 0.5:
		return `y = \frac{1}{2}x^{2}`
	case -0.5:
		return `y = -\frac{1}{2}x^{2}`
	case 1.5:
		return `y = \frac{3}{2}x^{2}`
	default:
		return `y = -\frac{3}{2}x^{2}`
	}
}

func absShiftFormula(shift int) string {
	if shift < 0 {
		return fmt.Sprintf("y = |x| - %d", -shift)
	}
	return fmt.Sprintf("y = |x| + %d", shift)
}

func absHorizFormula(shift int) string {
	if shift < 0 {
		return fmt.Sprintf("y = |x + %d|", -shift)
	}
	return fmt.Sprintf("y = |x - %d|", shift)
}

// transforms adds the "Растяжения и сдвиги" topic for assignment 11:
// matching transformed graphs to formulas and picking the formula of a
// single shown graph.
func (c *practiceCatalog) transforms() {
	promptMatch := "Установите соответствие между графиками функций и формулами. Запишите номера формул в порядке графиков, например: 1 2 3."
	for i := range 15 {
		shift := []int{-3, -2, -1, 2, 3}[i%5]
		horiz := []int{-3, -1, 1, 2, 3}[(i/3)%5]
		var third graphDef
		switch (i / 5) % 3 {
		case 0:
			reflect := []int{-2, -1, 1, 2}[i%4]
			third = graphDef{2, quadReflectFormula(reflect), func(x float64) float64 { return -x*x + float64(reflect) }}
		case 1:
			a := []float64{2, -2, 3, 0.5, 1.5}[i%5]
			third = graphDef{2, stretchFormula(a), func(x float64) float64 { return a * x * x }}
		default:
			if i%2 == 0 {
				absShift := []int{-2, -1, 1, 2}[(i/2)%4]
				third = graphDef{2, absShiftFormula(absShift), func(x float64) float64 { return math.Abs(x) + float64(absShift) }}
			} else {
				absHoriz := []int{-2, -1, 1, 2}[((i-1)/2)%4]
				third = graphDef{2, absHorizFormula(absHoriz), func(x float64) float64 { return math.Abs(x - float64(absHoriz)) }}
			}
		}
		defs := []graphDef{
			{0, quadShiftFormula(shift), func(x float64) float64 { return x*x + float64(shift) }},
			{1, quadHorizFormula(horiz), func(x float64) float64 { return (x - float64(horiz)) * (x - float64(horiz)) }},
			third,
		}
		graphs, choices, answer := matchingTask(defs, i%3, (i+1)%3)
		c.add(oge11Kind, "transforms", i, "", answer, taskDetails{
			Prompt:  promptMatch,
			Choices: choices,
			Figure:  &taskFigure{Kind: "graphs", Graphs: graphs},
		})
	}
	families := []func(int) graphDef{
		func(i int) graphDef {
			shift := []int{-3, -2, -1, 1, 2, 3}[i%6]
			return graphDef{0, quadShiftFormula(shift), func(x float64) float64 { return x*x + float64(shift) }}
		},
		func(i int) graphDef {
			horiz := []int{-3, -2, -1, 1, 2, 3}[(i+2)%6]
			return graphDef{1, quadHorizFormula(horiz), func(x float64) float64 { return (x - float64(horiz)) * (x - float64(horiz)) }}
		},
		func(i int) graphDef {
			a := []float64{2, -2, 3, 0.5, 1.5, -0.5}[i%6]
			return graphDef{2, stretchFormula(a), func(x float64) float64 { return a * x * x }}
		},
		func(i int) graphDef {
			if i%2 == 0 {
				shift := []int{-2, -1, 1, 2}[(i/2)%4]
				return graphDef{3, absShiftFormula(shift), func(x float64) float64 { return math.Abs(x) + float64(shift) }}
			}
			horiz := []int{-2, -1, 1, 2}[((i-1)/2)%4]
			return graphDef{3, absHorizFormula(horiz), func(x float64) float64 { return math.Abs(x - float64(horiz)) }}
		},
	}
	for i := range 12 {
		family := i % 4
		correct := families[family](i)
		choices, answer := options(i, correct.formula,
			families[family](i+1).formula, families[(family+1)%4](i+2).formula, families[(family+2)%4](i+3).formula)
		c.add(oge11Kind, "transforms", i+15, "", answer, taskDetails{
			Prompt:  "Какой формулой задан график функции, изображённый на рисунке?",
			Choices: choices,
			Figure:  &taskFigure{Kind: "graphs", Graphs: []graphPlot{{Label: "1", Points: graphPoints(correct.fn)}}},
		})
	}
}
