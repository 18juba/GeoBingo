# Grafana e logs

Opcional: siga primeiro o [guia de instalação](../README.md). Execute os comandos abaixo na raiz do projeto.

## Iniciar

```powershell
docker compose -f docker-compose.yml -f observability/docker-compose.yml up -d prometheus grafana loki alloy
```

Abra http://localhost:3001 (ou a porta configurada em `GRAFANA_PORT`) e entre com `GRAFANA_ADMIN_USER` e `GRAFANA_ADMIN_PASSWORD` do `.env`. No arquivo de exemplo, os valores são `admin` e `change-me`. Se essas variáveis não forem definidas, o Compose usa `admin` para ambos.

Abra o dashboard **GeoBingo - Overview** para acompanhar requisições, erros, geração de tabuleiros e logs. A senha inicial só é aplicada ao criar os dados do Grafana; editar o .env não troca a senha de uma instalação existente.

## Ver logs dos serviços

```powershell
docker compose -f docker-compose.yml -f observability/docker-compose.yml logs -f --tail 100 grafana prometheus loki alloy
```

Pressione Ctrl+C para sair.

## Parar apenas o dashboard e a coleta

```powershell
docker compose -f docker-compose.yml -f observability/docker-compose.yml stop grafana prometheus loki alloy
```

Os dados são preservados. Para iniciar novamente, repita o comando da seção Iniciar.

O comando down com os dois arquivos encerra também a API, o worker, o banco e o Redis. Para parar apenas a observabilidade, use stop como acima.

## Retenção

Por padrão, métricas e logs ficam disponíveis por 7 dias. Para alterar a retenção das métricas, configure PROMETHEUS_RETENTION no .env; a dos logs fica em observability/loki/config.yml.
