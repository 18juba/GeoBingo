# Observabilidade local do GeoBingo

Esta stack é opcional. A API e o worker funcionam sem Prometheus, Grafana, Loki ou Alloy.

## Subir a stack

Depois de iniciar a API e o worker:

```bash
docker compose -f docker-compose.yml -f observability/docker-compose.yml up -d prometheus grafana loki alloy
```

O Grafana ficará disponível em:

```text
http://localhost:3000
```

O dashboard GeoBingo - Overview é provisionado automaticamente. Ele mostra requisições, erros, latência, geração de tabuleiros, cache, dependências e logs recentes.

As métricas da API e do worker ficam somente na rede interna do Compose:

```text
backend:9090/metrics
worker:9091/metrics
```

O Prometheus as coleta a cada 15 segundos. O Loki mantém os logs locais por padrão durante 7 dias.

## Acesso

Por padrão, o usuário do Grafana é admin e a senha é admin. Em ambientes reais, defina GRAFANA_ADMIN_USER e GRAFANA_ADMIN_PASSWORD no .env antes de iniciar a stack.

## Encerrar

```bash
docker compose -f docker-compose.yml -f observability/docker-compose.yml down
```

Os volumes de métricas, dashboards, logs e posições do Alloy são mantidos. Para apagá-los também:

```bash
docker compose -f docker-compose.yml -f observability/docker-compose.yml down -v
```
