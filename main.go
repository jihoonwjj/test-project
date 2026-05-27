package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

type Todo struct {
	ID        int       `json:"id"`
	Text      string    `json:"text"`
	Done      bool      `json:"done"`
	CreatedAt time.Time `json:"created_at"`
}

func todoFilePath() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".todo.json"), nil
}

func loadTodos() ([]Todo, error) {
	path, err := todoFilePath()
	if err != nil {
		return nil, err
	}
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		return []Todo{}, nil
	}
	if err != nil {
		return nil, err
	}
	var todos []Todo
	if err := json.Unmarshal(data, &todos); err != nil {
		return nil, fmt.Errorf("~/.todo.json 파일이 손상되었습니다. 삭제 후 다시 시도하세요: %w", err)
	}
	return todos, nil
}

func saveTodos(todos []Todo) error {
	path, err := todoFilePath()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(todos, "", "  ")
	if err != nil {
		return err
	}
	tmp := path + ".tmp"
	if err := os.WriteFile(tmp, data, 0644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

func nextID(todos []Todo) int {
	max := 0
	for _, t := range todos {
		if t.ID > max {
			max = t.ID
		}
	}
	return max + 1
}

func cmdAdd(text string) error {
	todos, err := loadTodos()
	if err != nil {
		return err
	}
	todo := Todo{
		ID:        nextID(todos),
		Text:      text,
		Done:      false,
		CreatedAt: time.Now(),
	}
	todos = append(todos, todo)
	if err := saveTodos(todos); err != nil {
		return err
	}
	fmt.Printf("추가됨: [%d] %s\n", todo.ID, todo.Text)
	return nil
}

func cmdList() error {
	todos, err := loadTodos()
	if err != nil {
		return err
	}
	if len(todos) == 0 {
		fmt.Println("할일이 없습니다.")
		return nil
	}
	for _, t := range todos {
		mark := " "
		if t.Done {
			mark = "x"
		}
		fmt.Printf("[%s] %d. %s\n", mark, t.ID, t.Text)
	}
	return nil
}

func cmdDone(id int) error {
	todos, err := loadTodos()
	if err != nil {
		return err
	}
	for i, t := range todos {
		if t.ID == id {
			todos[i].Done = true
			if err := saveTodos(todos); err != nil {
				return err
			}
			fmt.Printf("완료: [%d] %s\n", t.ID, t.Text)
			return nil
		}
	}
	return fmt.Errorf("ID %d를 찾을 수 없습니다", id)
}

func cmdDelete(id int) error {
	todos, err := loadTodos()
	if err != nil {
		return err
	}
	for i, t := range todos {
		if t.ID == id {
			todos = append(todos[:i], todos[i+1:]...)
			if err := saveTodos(todos); err != nil {
				return err
			}
			fmt.Printf("삭제됨: [%d] %s\n", t.ID, t.Text)
			return nil
		}
	}
	return fmt.Errorf("ID %d를 찾을 수 없습니다", id)
}

func usage() {
	fmt.Println(`사용법:
  todo add "할일 내용"   할일 추가
  todo list             목록 보기
  todo done <id>        완료 처리
  todo delete <id>      삭제`)
}

func main() {
	if len(os.Args) < 2 {
		usage()
		os.Exit(1)
	}

	var err error
	switch os.Args[1] {
	case "add":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "오류: 할일 내용을 입력하세요")
			os.Exit(1)
		}
		err = cmdAdd(strings.Join(os.Args[2:], " "))
	case "list":
		err = cmdList()
	case "done":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "오류: ID를 입력하세요")
			os.Exit(1)
		}
		id, e := strconv.Atoi(os.Args[2])
		if e != nil {
			fmt.Fprintln(os.Stderr, "오류: ID는 숫자여야 합니다")
			os.Exit(1)
		}
		err = cmdDone(id)
	case "delete":
		if len(os.Args) < 3 {
			fmt.Fprintln(os.Stderr, "오류: ID를 입력하세요")
			os.Exit(1)
		}
		id, e := strconv.Atoi(os.Args[2])
		if e != nil {
			fmt.Fprintln(os.Stderr, "오류: ID는 숫자여야 합니다")
			os.Exit(1)
		}
		err = cmdDelete(id)
	default:
		usage()
		os.Exit(1)
	}

	if err != nil {
		fmt.Fprintln(os.Stderr, "오류:", err)
		os.Exit(1)
	}
}
