package main

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strconv"
	"strings"
)

func demoStatements() []Statement {
	return []Statement{
		{ID: 1, Witness: "Вера", Person: "Илья", Place: archive, At: 18*60 + 7},
		{ID: 2, Witness: "Антон", Person: "Илья", Place: lab, At: 18*60 + 10},
		{ID: 3, Witness: "Лена", Person: "Илья", Place: lobby, At: 18*60 + 17},
		{ID: 4, Witness: "Антон", Person: "Маша", Place: lobby, At: 18*60 + 5},
		{ID: 5, Witness: "Вера", Person: "Маша", Place: archive, At: 18*60 + 9},
		{ID: 6, Witness: "Лена", Person: "Маша", Place: archive, At: 18*60 + 12},
	}
}

func main() {
	if err := run(os.Stdin, os.Stdout); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func run(input io.Reader, output io.Writer) error {
	scanner := bufio.NewScanner(input)
	statements := demoStatements()
	fmt.Fprintln(output, "КОМНАТА ДОПРОСОВ")
	fmt.Fprintln(output, "Дело №1. Из университетской лаборатории пропал прототип.")
	fmt.Fprintln(output, "Сопоставьте показания о перемещениях участников.")

	for {
		fmt.Fprintln(output, "\n1. Хронология\n2. Изменить время показания\n3. Проверить показания\n0. Выход")
		fmt.Fprint(output, "> ")
		if !scanner.Scan() {
			return scanner.Err()
		}

		switch strings.TrimSpace(scanner.Text()) {
		case "1":
			for _, statement := range chronological(statements) {
				fmt.Fprintf(output, "#%d  %s  %s  [%s]  свидетель: %s\n",
					statement.ID, statement.At, statement.Person, statement.Place, statement.Witness)
			}
		case "2":
			fmt.Fprintln(output, "Введите номер показания и новое время через пробел (например, 2 18:13).")
			if !scanner.Scan() {
				return scanner.Err()
			}
			fmt.Fprintln(output, reviseTime(statements, scanner.Text()))
		case "3":
			showContradictions(output, findContradictions(statements))
		case "0":
			return nil
		default:
			fmt.Fprintln(output, "Выберите пункт меню от 0 до 3.")
		}
	}
}

func reviseTime(statements []Statement, input string) string {
	fields := strings.Fields(input)
	if len(fields) != 2 {
		return "Введите номер показания и время в формате ЧЧ:ММ."
	}
	id, err := strconv.Atoi(fields[0])
	if err != nil {
		return "Номер показания должен быть целым числом."
	}
	minute, err := parseMinute(fields[1])
	if err != nil {
		return err.Error()
	}

	for i := range statements {
		if statements[i].ID == id {
			previous := statements[i].At
			statements[i].At = minute
			return fmt.Sprintf("Показание #%d: %s → %s.", id, previous, minute)
		}
	}
	return fmt.Sprintf("Показание #%d не найдено.", id)
}

func showContradictions(output io.Writer, conflicts []Contradiction) {
	if len(conflicts) == 0 {
		fmt.Fprintln(output, "Противоречий по времени переходов не найдено.")
		return
	}
	for _, conflict := range conflicts {
		fmt.Fprintf(output, "Противоречие — %s: #%d (%s, %s, свидетель %s) → #%d (%s, %s, свидетель %s).\n",
			conflict.Earlier.Person,
			conflict.Earlier.ID, conflict.Earlier.At, conflict.Earlier.Place, conflict.Earlier.Witness,
			conflict.Later.ID, conflict.Later.At, conflict.Later.Place, conflict.Later.Witness)
		fmt.Fprintf(output, "Между отметками прошло %d мин. На переход нужно не меньше %d мин.\n",
			conflict.Elapsed, conflict.Required)
	}
}
