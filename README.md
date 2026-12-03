# uptime-checker-go

CLI em Go que verifica se uma lista de endpoints HTTP está no ar, de forma concorrente.
Útil para rodar em um cron, em um pipeline de CI ou como um "smoke test" depois de um deploy.

## Funcionalidades

- Checagens concorrentes com limite de workers (goroutines + semáforo)
- Timeout e status HTTP esperado configuráveis por endpoint
- Saída em tabela com status, código HTTP e latência
- **Exit code 1** se algum endpoint estiver fora do ar (fácil de integrar com alertas e CI)
- Modo contínuo com `-interval`
- Testes com `httptest` e CI no GitHub Actions

## Como usar

```bash
cp config.example.json config.json
go run . -config config.json
```

Rodando em loop a cada 30 segundos:

```bash
go run . -config config.json -interval 30s
```

Exemplo de saída:

```
[2026-12-03T10:00:00Z]
NAME         STATUS  CODE  LATENCY  ERROR
google       UP      200   142ms    -
github-api   UP      200   98ms     -
httpbin-204  UP      204   310ms    -
3/3 up
```

## Configuração

```json
[
  { "name": "api", "url": "https://minha-api.com/health", "expected_status": 200, "timeout_ms": 3000 }
]
```

| Campo             | Padrão | Descrição                         |
|-------------------|--------|-----------------------------------|
| `name`            | —      | Nome exibido no relatório         |
| `url`             | —      | URL a ser verificada (GET)        |
| `expected_status` | `200`  | Código HTTP considerado "UP"      |
| `timeout_ms`      | `5000` | Tempo máximo de espera da resposta |

## Testes

```bash
go test -race ./...
```

## Estrutura

```
.
├── main.go              # CLI: flags, leitura do config e saída
└── checker/
    ├── checker.go       # lógica de checagem concorrente
    └── checker_test.go
```
