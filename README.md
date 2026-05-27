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
