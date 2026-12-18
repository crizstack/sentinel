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

Guardar histórico, calcular percentis de latência e enviar alertas.
