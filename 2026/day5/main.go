package main

import (
	_ "embed"
	"fmt"
	"strconv"
	"strings"
)

//go:embed input
var data string

type Button struct {
	action  string
	value   int
	replace int
}

func ParseButtons(data string) []Button {
	buttons := make([]Button, 0)

	for button := range strings.SplitSeq(data, " ") {
		button = strings.ReplaceAll(strings.ReplaceAll(button, "[", ""), "]", "")

		switch {
		case button[0] == '*' || button[0] == '/':
			value, _ := strconv.Atoi(button[1:])
			buttons = append(buttons, Button{action: string(button[0]), value: value})

		case strings.Contains(button, "->"):
			numbers := strings.Split(button, "->")
			from, _ := strconv.Atoi(numbers[0])
			to, _ := strconv.Atoi(numbers[1])
			buttons = append(buttons, Button{action: "swap", value: from, replace: to})

		case button == "oct" || button == "bksp":
			buttons = append(buttons, Button{action: button})

		default:
			value, _ := strconv.Atoi(button)
			buttons = append(buttons, Button{action: "append", value: value})
		}

	}

	return buttons
}

func Press(button Button, display int) int {
	var ret int

	switch button.action {
	case "append":
		ret = display*10 + button.value
	case "*":
		ret = display * button.value
	case "/":
		ret = display / button.value
	case "swap":
		ret, _ = strconv.Atoi(strings.ReplaceAll(strconv.Itoa(display), strconv.Itoa(button.value), strconv.Itoa(button.replace)))
	case "oct":
		v, _ := strconv.ParseInt(strconv.FormatInt(int64(display), 8), 10, 0)
		ret = int(v)
	case "bksp":
		ret = display / 10
	}

	return ret
}

func KeepPressing(buttons []Button, display int, depth int, m map[int]int) {
	if depth == 0 {
		return
	}

	for _, button := range buttons {
		updatedDisplay := Press(button, display)

		if updatedDisplay <= 9999 {
			_, seen := m[updatedDisplay]
			if !seen || depth > 0 {
				m[updatedDisplay] = 1
				KeepPressing(buttons, updatedDisplay, depth-1, m)
			}
		}
	}
}

func SumReachableDisplays(buttons []Button, press int) int {
	m := make(map[int]int)
	KeepPressing(buttons, 0, press, m)

	total := 0
	for display := range m {
		total += display
	}

	return total
}

func main() {
	buttons := ParseButtons(data)

	fmt.Println("Part 1:", SumReachableDisplays(buttons, 3))
	fmt.Println("Part 2:", SumReachableDisplays(buttons, -1))
}
