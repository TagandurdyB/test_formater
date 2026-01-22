package main

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"strings"
)

type Question struct {
	Text        string
	Options     map[string]string
	RightAnswer string
	OrderedKeys []string
}

func main() {
	// Open input file
	file, err := os.Open("input.txt")
	if err != nil {
		panic(err)
	}
	defer file.Close()

	scanner := bufio.NewScanner(file)

	questions := make([]Question, 0)
	answerLines := make([]string, 0)
	collectAnswers := false

	// Read and categorize lines
	for scanner.Scan() {
		line := scanner.Text()
		if strings.TrimSpace(line) == "JOGAPLARY:" {
			collectAnswers = true
			continue
		}
		if collectAnswers {
			answerLines = append(answerLines, line)

		} else {
			if matched, _ := regexp.MatchString(`^\s*\d+[\).]`, line); matched {
				q := Question{Options: make(map[string]string)}
				// Detect whether it's using `)` or `.`
				splitIdx := strings.IndexAny(line, ").")
				if splitIdx != -1 {
					q.Text = strings.TrimSpace(line[splitIdx+1:])
				}
				print("\nQues:=", q.Text, "\n")
				questions = append(questions, q)
			} else if len(questions) > 0 {
				line = strings.TrimSpace(line)

				// Match answers like: a) demirgazyk   b) gündogar   ç) günbatar   d) günorta
				if matched, _ := regexp.MatchString(`^[ \t]*[a-dçа]\)`, line); matched {
					key := string(line[strings.Index(line, ")")-1])
					if key == "ç" || key == "§" {
						key = "c"
					} else if key == "°" {
						key = "a"
					}
					val := strings.TrimSpace(line[strings.Index(line, ")")+1:])
					lastIdx := len(questions) - 1
					questions[lastIdx].Options[key] = val
					questions[lastIdx].OrderedKeys = append(questions[lastIdx].OrderedKeys, key)
					print("options:=", key, "-", val, "    ")
				}
			}
		}
	}

	// Parse answer list
	answers := make([]string, 0)
	for i := 0; i < len(answerLines)-1; i += 2 {
		numLine := strings.Fields(answerLines[i])
		ansLine := strings.Fields(answerLines[i+1])

		if len(numLine) != len(ansLine) {
			fmt.Fprintf(os.Stderr, "Warning: line %d answer count mismatch\n", i)
			continue
		}

		answers = append(answers, ansLine...)
	}

	fmt.Println("Answers:", answers)

	// Match answers to questions
	for i := range questions {
		if i >= len(answers) {
			break
		}
		answer := answers[i]
		if answer == "ç" || answer == "Ç" {
			answer = "c"
		} else if answer == "а" {
			answer = "a"
		}
		questions[i].RightAnswer = answer
	}

	// Write to output file
	output, err := os.Create("output.txt")
	if err != nil {
		panic(err)
	}
	defer output.Close()

	writer := bufio.NewWriter(output)
	// fmt.Fprintln(writer, "#Question\tRightAnswer\twrongAnswer1\twrongAnswer2\twrongAnswer3")
	for _, q := range questions {
		// print("Options:=|", q.Text, "|     |", q.RightAnswer, "|  |", q.RightAnswer == "", "|   |", q.Options[q.RightAnswer], "|\n")

		right, ok := q.Options[q.RightAnswer]
		if !ok {
			right = "[UNKNOWN]"
		}

		wrongs := make([]string, 0)
		for _, key := range q.OrderedKeys {
			if key != q.RightAnswer {
				wrongs = append(wrongs, q.Options[key])
			}
		}

		// Pad to 3 wrong answers if missing
		for len(wrongs) < 3 {
			wrongs = append(wrongs, "")
		}

		fmt.Fprintf(writer, "%s\t%s\t%s\t%s\t%s\n", q.Text, right, wrongs[0], wrongs[1], wrongs[2])

	}
	writer.Flush()
}
