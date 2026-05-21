# CLI 할일 관리자 (Go) Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Go 표준 라이브러리만 사용한 단일 바이너리 CLI 할일 관리자 구현

**Architecture:** `main.go` 단일 파일에 데이터 모델, 파일 I/O, 명령어 핸들러를 모두 구현. `~/.todo.json`에 JSON으로 데이터 저장. 외부 패키지 없음.

**Tech Stack:** Go (표준 라이브러리: `encoding/json`, `os`, `path/filepath`, `strconv`, `time`, `fmt`)

---

## 파일 구조

| 파일 | 역할 |
|------|------|
| `go.mod` | Go 모듈 정의 |
| `main.go` | 전체 구현 (데이터 모델, I/O, 명령어 핸들러, main) |
| `README.md` | 빌드 및 사용법 |

---

### Task 1: Go 모듈 초기화

**Files:**
- Create: `go.mod`
- Create: `main.go` (스켈레톤)

- [ ] **Step 1: go.mod 생성**

```bash
cd C:\Users\user\Documents\github\test-project
go mod init todo
```

Expected output:
```
go: creating new go.mod: module todo
```

- [ ] **Step 2: main.go 스켈레톤 작성**

`main.go` 전체 내용:

```go
package main

import "fmt"

func main() {
	fmt.Println("todo")
}
```

- [ ] **Step 3: 빌드 확인**

```bash
go build -o todo.exe .
```

Expected: 에러 없이 `todo.exe` 생성됨

- [ ] **Step 4: 커밋**

```bash
git add go.mod main.go
git commit -m "feat: init Go module"
```

---

### Task 2: 데이터 모델 + 파일 I/O

**Files:**
- Modify: `main.go`

- [ ] **Step 1: main.go를 아래 내용으로 교체**

```go
package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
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
		return nil, err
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
	return os.WriteFile(path, data, 0644)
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

func main() {
	fmt.Println("todo")
}
```

- [ ] **Step 2: 빌드 확인**

```bash
go build -o todo.exe .
```

Expected: 에러 없음

- [ ] **Step 3: 커밋**

```bash
git add main.go
git commit -m "feat: add Todo data model and file I/O"
```

---

### Task 3: list + add 명령어 구현

**Files:**
- Modify: `main.go`

- [ ] **Step 1: cmdList, cmdAdd 함수를 `nextID` 아래에 추가**

```go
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
```

- [ ] **Step 2: 빌드 확인**

```bash
go build -o todo.exe .
```

Expected: 에러 없음

- [ ] **Step 3: 커밋**

```bash
git add main.go
git commit -m "feat: implement add and list commands"
```

---

### Task 4: done + delete 명령어 구현

**Files:**
- Modify: `main.go`

- [ ] **Step 1: cmdDone, cmdDelete 함수를 `cmdList` 아래에 추가**

```go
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
```

- [ ] **Step 2: 빌드 확인**

```bash
go build -o todo.exe .
```

Expected: 에러 없음

- [ ] **Step 3: 커밋**

```bash
git add main.go
git commit -m "feat: implement done and delete commands"
```

---

### Task 5: main() 명령어 디스패치 + 에러 처리

**Files:**
- Modify: `main.go` — `main()` 함수 교체, import에 `strconv` 추가

- [ ] **Step 1: import 블록을 아래로 교체**

```go
import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"time"
)
```

- [ ] **Step 2: usage 함수와 main 함수를 아래로 교체**

```go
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
		err = cmdAdd(os.Args[2])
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
```

- [ ] **Step 3: 빌드**

```bash
go build -o todo.exe .
```

Expected: 에러 없음, `todo.exe` 생성

- [ ] **Step 4: 수동 스모크 테스트**

```bash
.\todo.exe list
# Expected: 할일이 없습니다.

.\todo.exe add "운동하기"
# Expected: 추가됨: [1] 운동하기

.\todo.exe add "코드 리뷰"
# Expected: 추가됨: [2] 코드 리뷰

.\todo.exe list
# Expected:
# [ ] 1. 운동하기
# [ ] 2. 코드 리뷰

.\todo.exe done 1
# Expected: 완료: [1] 운동하기

.\todo.exe list
# Expected:
# [x] 1. 운동하기
# [ ] 2. 코드 리뷰

.\todo.exe delete 1
# Expected: 삭제됨: [1] 운동하기

.\todo.exe list
# Expected:
# [ ] 2. 코드 리뷰

.\todo.exe done 99
# Expected: 오류: ID 99를 찾을 수 없습니다
```

- [ ] **Step 5: 커밋**

```bash
git add main.go
git commit -m "feat: wire up main dispatch and error handling"
```

---

### Task 6: README 작성

**Files:**
- Create: `README.md`

- [ ] **Step 1: README.md 작성**

```markdown
# todo

터미널에서 쓰는 간단한 할일 관리자. Go 표준 라이브러리만 사용.

## 빌드

```bash
go build -o todo.exe .
```

## 사용법

```bash
todo add "할일 내용"   # 추가
todo list             # 목록 보기
todo done <id>        # 완료 처리
todo delete <id>      # 삭제
```

## 데이터 저장 위치

`~/.todo.json`
```

- [ ] **Step 2: 커밋**

```bash
git add README.md
git commit -m "docs: add README"
```
