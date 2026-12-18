# Sentinel

Monitor de disponibilidade HTTP com registros JSON por linha. Use somente endpoints próprios ou autorizados.

Versão inicial para demonstração local com dados fictícios. Requer Go 1.24.

## Executar

```sh
go run . -url http://127.0.0.1:9000/ -every 2s -n 5
```

Para testar, rode python -m http.server 9000 --bind 127.0.0.1 em outra pasta vazia e interrompa o servidor durante a coleta. Use -n 0 para monitorar até Ctrl+C.

## Como funciona

Uma resposta 2xx indica disponibilidade. O monitor não segue redirecionamentos. O limite é de quatro segundos por consulta. A primeira falha gera incident e a recuperação gera recovered. Status zero indica falha de transporte.

## Verificar

```sh
go test -race ./...
go vet ./...
```

## Próxima etapa

Enviar alertas e separar incidentes por serviço.

## Histórico e relatório

```sh
go run . -report example.jsonl
go run . -url http://127.0.0.1:9000/ -n 5 -history history.jsonl
go run . -report history.jsonl
```

Use um arquivo por serviço. O histórico cresce a cada consulta. O exemplo tem cinco amostras, duas falhas consecutivas e um incidente. A disponibilidade é de 60% das consultas, sem ponderação por tempo. P50 e P95 consideram apenas respostas 2xx, pelo método do posto mais próximo. Sem sucessos, ambos aparecem como zero. O relatório ordena as latências em memória.
