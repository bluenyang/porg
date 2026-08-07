# porg

학습용 PostgreSQL 호환 DBMS입니다.

최종 목표는 PostgreSQL 타입·SQL과 호환되는 엔진을 만들고, 다른 프로젝트에서 Postgres 대신 Docker 또는 단일 바이너리로 올려 테스트할 수 있는 수준까지 가는 것입니다.

## 로드맵

1. Wire protocol (진행 중)
2. 인메모리 DB
3. 영속성 DBMS
4. PostgreSQL 타입·SQL 호환 확대

## 현재 상태

TCP `:5432`에서 Postgres FE/BE **StartupMessage**를 읽어 `user` / `database`를 로그에 남깁니다.

아직 없는 것:

- AuthenticationOk / ReadyForQuery 응답
- SQL 실행
- 스토리지

그래서 `psql`로 붙어도 프롬프트까지는 가지 않습니다. 서버 로그에 접속 파라미터가 찍히는지 확인하는 단계입니다.

## 요구 사항

- Go 1.26+

## 실행

```bash
go run ./cmd/porg
```

다른 터미널에서 (SSL 비활성):

```bash
psql "host=127.0.0.1 port=5432 user=test dbname=test sslmode=disable"
```

서버 쪽에 비슷한 로그가 보이면 Startup 수신까지는 동작하는 것입니다.

```text
client connected: user test, database test
```

## 구조

```text
cmd/porg/          진입점
internal/wire/     PostgreSQL FE/BE 프로토콜
```

## 참고

- [PostgreSQL Frontend/Backend Protocol](https://www.postgresql.org/docs/current/protocol.html)
- [Message Formats](https://www.postgresql.org/docs/current/protocol-message-formats.html)
