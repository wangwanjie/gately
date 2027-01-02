# API de administração do Gately

A API de administração do Gately serve para gerenciamento em lote por scripts e automação.

Autenticação: crie um token na página "Tokens de API" da administração e envie no cabeçalho da requisição `Authorization: Bearer gtl_xxxx`.

Permissões: cada token possui apenas as permissões marcadas na criação, no formato `<módulo>:read` ou `<módulo>:write`; a permissão de escrita inclui a de leitura. As interfaces de conta, verificação em duas etapas, gerenciamento de tokens, backup, restauração, reinício e configurações do sistema só podem ser usadas com sessão de login.

O corpo da requisição usa `Content-Type: application/json`; os erros são sempre retornados como `{"error": "descrição"}`.

Módulos desativados em "Configurações → Módulos" não oferecem API: seus endpoints retornam 403 e deixam de aparecer na documentação da API da instância em execução. Módulos não incluídos em uma compilação personalizada (build.gately.cn) retornam 404 em seus endpoints, informando que o módulo não está incluído nesta compilação, e também não aparecem na documentação da API da instância em execução.

Site oficial: https://gately.cn

A descrição legível por máquina está em `openapi.json` (OpenAPI 3.0) no mesmo diretório.

## Início rápido

```bash
# Ver o status do sistema (requer status:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/status

# Listar todas as tarefas DDNS (requer ddns:read)
curl -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks

# Sincronizar uma tarefa DDNS imediatamente (requer ddns:write; a key vem da lista retornada no passo anterior)
curl -X POST -H "Authorization: Bearer gtl_xxxx" http://localhost:16680/api/ddns/tasks/<key>/sync
```

## Permissões

| Domínio de permissão | Nome | Permissões disponíveis |
| --- | --- | --- |
| `portforward` | Encaminhamento de portas | `portforward:read`、`portforward:write` |
| `protoroute` | Roteamento por protocolo | `protoroute:read`、`protoroute:write` |
| `ddns` | DNS dinâmico | `ddns:read`、`ddns:write` |
| `stun` | Travessia STUN | `stun:read`、`stun:write` |
| `tailscale` | Rede Tailscale | `tailscale:read`、`tailscale:write` |
| `netbird` | Rede NetBird | `netbird:read`、`netbird:write` |
| `easytier` | Rede EasyTier | `easytier:read`、`easytier:write` |
| `wireguard` | Rede WireGuard | `wireguard:read`、`wireguard:write` |
| `frp` | Travessia de rede interna frp | `frp:read`、`frp:write` |
| `cloudflared` | Túnel Cloudflare | `cloudflared:read`、`cloudflared:write` |
| `ssl` | Certificado SSL | `ssl:read`、`ssl:write` |
| `waf` | Firewall WAF | `waf:read`、`waf:write` |
| `webservice` | Serviço web | `webservice:read`、`webservice:write` |
| `guard` | Prevenção de intrusão | `guard:read`、`guard:write` |
| `knock` | Port knocking | `knock:read`、`knock:write` |
| `wol` | Wake-on-LAN | `wol:read`、`wol:write` |
| `webterminal` | Terminal web | `webterminal:read`、`webterminal:write` |
| `cron` | Tarefa agendada | `cron:read`、`cron:write` |
| `docker` | Gerenciamento do Docker | `docker:read`、`docker:write` |
| `webdav` | Serviço WebDAV | `webdav:read`、`webdav:write` |
| `ftp` | Serviço FTP | `ftp:read`、`ftp:write` |
| `smb` | Serviço SMB | `smb:read`、`smb:write` |
| `filebrowser` | File Browser | `filebrowser:read`、`filebrowser:write` |
| `storage` | Montagens de armazenamento | `storage:read`、`storage:write` |
| `rclone` | Montagem rclone | `rclone:read`、`rclone:write` |
| `notify` | Central de notificações | `notify:read`、`notify:write` |
| `ntfy` | ntfy | `ntfy:read`、`ntfy:write` |
| `perf` | Desempenho | `perf:read`、`perf:write` |
| `uptime` | Monitoramento de disponibilidade | `uptime:read`、`uptime:write` |
| `nettools` | Diagnóstico de rede | `nettools:read`、`nettools:write` |
| `backup` | Backup de configuração | `backup:read`、`backup:write` |
| `status` | Estado do sistema | `status:read` |
| `logs` | Log do sistema | `logs:read` |
| `metrics` | Métricas (Prometheus) | `metrics:read` |
| `import` | Importação de configuração do Lucky | `import:write` |
| `fileusers` | Usuários compartilhados dos serviços de arquivos | `fileusers:read`、`fileusers:write` |
| `dnscreds` | Credenciais de provedores DNS | `dnscreds:read`、`dnscreds:write` |

Curingas: `*:read` significa somente leitura em todos os módulos; `*:write` ou `*` significa leitura e escrita em todos os módulos.

## Encaminhamento de portas

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/portforward/logs` | `portforward:read` | Ver logs de execução do módulo |
| GET | `/api/portforward/logs/sources` | `portforward:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/portforward/logs/export` | `portforward:read` | Exportar logs do módulo |
| GET | `/api/portforward/logs/context` | `portforward:read` | Ver o contexto de um log de módulo |
| GET | `/api/portforward/logs/stats` | `portforward:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/portforward/logs/debug` | `portforward:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/portforward/logs/debug` | `portforward:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/portforward/logs/debug` | `portforward:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/portforward/logs` | `portforward:write` | Limpar logs de execução do módulo |
| GET | `/api/portforward/rules` | `portforward:read` | Listar Regra de encaminhamento de portas |
| POST | `/api/portforward/rules` | `portforward:write` | Adicionar Regra de encaminhamento de portas |
| POST | `/api/portforward/rules/{key}/copy` | `portforward:write` | Duplicar Regra de encaminhamento de portas |
| PUT | `/api/portforward/rules/{key}` | `portforward:write` | Modificar Regra de encaminhamento de portas |
| DELETE | `/api/portforward/rules/{key}` | `portforward:write` | Excluir Regra de encaminhamento de portas |
| PUT | `/api/portforward/rules/{key}/enable` | `portforward:write` | Ativar ou desativar Regra de encaminhamento de portas |
| PUT | `/api/portforward/rules-order` | `portforward:write` | Reordenar Regra de encaminhamento de portas |
| PUT | `/api/portforward/rules-enable` | `portforward:write` | Ativar ou desativar em lote: Regra de encaminhamento de portas |
| POST | `/api/portforward/rules-delete` | `portforward:write` | Excluir em lote: Regra de encaminhamento de portas |
| PUT | `/api/portforward/rules-group` | `portforward:write` | Definir o grupo de vários itens: Regra de encaminhamento de portas |
| GET | `/api/portforward/settings` | `portforward:read` | Ler configurações globais do encaminhamento de portas |
| PUT | `/api/portforward/settings` | `portforward:write` | Salvar configurações globais do encaminhamento de portas |

## Roteamento por protocolo

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/protoroute/logs` | `protoroute:read` | Ver logs de execução do módulo |
| GET | `/api/protoroute/logs/sources` | `protoroute:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/protoroute/logs/export` | `protoroute:read` | Exportar logs do módulo |
| GET | `/api/protoroute/logs/context` | `protoroute:read` | Ver o contexto de um log de módulo |
| GET | `/api/protoroute/logs/stats` | `protoroute:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/protoroute/logs/debug` | `protoroute:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/protoroute/logs/debug` | `protoroute:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/protoroute/logs/debug` | `protoroute:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/protoroute/logs` | `protoroute:write` | Limpar logs de execução do módulo |
| GET | `/api/protoroute/rules` | `protoroute:read` | Listar regra de roteamento por protocolo |
| POST | `/api/protoroute/rules` | `protoroute:write` | Adicionar regra de roteamento por protocolo |
| POST | `/api/protoroute/rules/{key}/copy` | `protoroute:write` | Duplicar regra de roteamento por protocolo |
| PUT | `/api/protoroute/rules/{key}` | `protoroute:write` | Modificar regra de roteamento por protocolo |
| DELETE | `/api/protoroute/rules/{key}` | `protoroute:write` | Excluir regra de roteamento por protocolo |
| PUT | `/api/protoroute/rules/{key}/enable` | `protoroute:write` | Ativar ou desativar regra de roteamento por protocolo |
| PUT | `/api/protoroute/rules-order` | `protoroute:write` | Reordenar regra de roteamento por protocolo |
| PUT | `/api/protoroute/rules-enable` | `protoroute:write` | Ativar ou desativar em lote: regra de roteamento por protocolo |
| POST | `/api/protoroute/rules-delete` | `protoroute:write` | Excluir em lote: regra de roteamento por protocolo |
| PUT | `/api/protoroute/rules-group` | `protoroute:write` | Definir o grupo de vários itens: regra de roteamento por protocolo |
| GET | `/api/protoroute/settings` | `protoroute:read` | Ler as configurações do roteamento por protocolo |
| PUT | `/api/protoroute/settings` | `protoroute:write` | Salvar as configurações do roteamento por protocolo |

## DNS dinâmico

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/ddns/logs` | `ddns:read` | Ver logs de execução do módulo |
| GET | `/api/ddns/logs/sources` | `ddns:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/ddns/logs/export` | `ddns:read` | Exportar logs do módulo |
| GET | `/api/ddns/logs/context` | `ddns:read` | Ver o contexto de um log de módulo |
| GET | `/api/ddns/logs/stats` | `ddns:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/ddns/logs/debug` | `ddns:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/ddns/logs/debug` | `ddns:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/ddns/logs/debug` | `ddns:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/ddns/logs` | `ddns:write` | Limpar logs de execução do módulo |
| GET | `/api/ddns/tasks` | `ddns:read` | Listar Tarefa DDNS |
| POST | `/api/ddns/tasks` | `ddns:write` | Adicionar Tarefa DDNS |
| POST | `/api/ddns/tasks/{key}/copy` | `ddns:write` | Duplicar Tarefa DDNS |
| PUT | `/api/ddns/tasks/{key}` | `ddns:write` | Modificar Tarefa DDNS |
| DELETE | `/api/ddns/tasks/{key}` | `ddns:write` | Excluir Tarefa DDNS |
| PUT | `/api/ddns/tasks/{key}/enable` | `ddns:write` | Ativar ou desativar Tarefa DDNS |
| PUT | `/api/ddns/tasks-order` | `ddns:write` | Reordenar Tarefa DDNS |
| PUT | `/api/ddns/tasks-enable` | `ddns:write` | Ativar ou desativar em lote: Tarefa DDNS |
| POST | `/api/ddns/tasks-delete` | `ddns:write` | Excluir em lote: Tarefa DDNS |
| PUT | `/api/ddns/tasks-group` | `ddns:write` | Definir o grupo de vários itens: Tarefa DDNS |
| GET | `/api/ddns/tasks/{key}/secrets` | `ddns:write` | Ver segredos em texto puro |
| POST | `/api/ddns/tasks/{key}/sync` | `ddns:write` | Sincronizar uma tarefa DDNS imediatamente |
| DELETE | `/api/ddns/tasks/{key}/records/{rec}` | `ddns:write` | Excluir um registro de uma tarefa DDNS |
| POST | `/api/ddns/tasks/{key}/remote-delete` | `ddns:write` | Excluir no provedor DNS os registros de uma tarefa DDNS |
| PUT | `/api/ddns/tasks/{key}/records-layout` | `ddns:write` | Reordenar e agrupar os registros DNS de uma tarefa |
| GET | `/api/ddns/providers` | `ddns:read` | Listar provedores de DNS suportados e seus parâmetros necessários |
| GET | `/api/ddns/netinterfaces` | `ddns:read` | Listar placas de rede e endereços desta máquina |
| GET | `/api/ddns/dhcpv6-leases` | `ddns:read` | Listar dispositivos com concessões DHCPv6 atuais do odhcpd no OpenWrt (agrupados por DUID) |
| POST | `/api/ddns/iptest` | `ddns:write` | Testar a obtenção do IP público |
| POST | `/api/ddns/test-webhook` | Somente sessão de login | Chama o webhook uma vez com a configuração (ainda não salva) da tarefa; retorna os valores das variáveis, a requisição gerada e a resposta |
| GET | `/api/ddns/defaults` | `ddns:read` | Ler valores padrão do DDNS |
| GET | `/api/ddns/settings` | `ddns:read` | Ler configurações globais do DDNS |
| PUT | `/api/ddns/settings` | `ddns:write` | Salvar configurações globais do DDNS |

## Travessia STUN

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/stun/logs` | `stun:read` | Ver logs de execução do módulo |
| GET | `/api/stun/logs/sources` | `stun:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/stun/logs/export` | `stun:read` | Exportar logs do módulo |
| GET | `/api/stun/logs/context` | `stun:read` | Ver o contexto de um log de módulo |
| GET | `/api/stun/logs/stats` | `stun:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/stun/logs/debug` | `stun:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/stun/logs/debug` | `stun:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/stun/logs/debug` | `stun:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/stun/logs` | `stun:write` | Limpar logs de execução do módulo |
| GET | `/api/stun/rules` | `stun:read` | Listar Regra STUN |
| POST | `/api/stun/rules` | `stun:write` | Adicionar Regra STUN |
| POST | `/api/stun/rules/{key}/copy` | `stun:write` | Duplicar Regra STUN |
| PUT | `/api/stun/rules/{key}` | `stun:write` | Modificar Regra STUN |
| DELETE | `/api/stun/rules/{key}` | `stun:write` | Excluir Regra STUN |
| PUT | `/api/stun/rules/{key}/enable` | `stun:write` | Ativar ou desativar Regra STUN |
| PUT | `/api/stun/rules-order` | `stun:write` | Reordenar Regra STUN |
| PUT | `/api/stun/rules-enable` | `stun:write` | Ativar ou desativar em lote: Regra STUN |
| POST | `/api/stun/rules-delete` | `stun:write` | Excluir em lote: Regra STUN |
| PUT | `/api/stun/rules-group` | `stun:write` | Definir o grupo de vários itens: Regra STUN |
| POST | `/api/stun/rules/{key}/restart` | `stun:write` | Reiniciar uma regra STUN |
| GET | `/api/stun/netinterfaces` | `stun:read` | Listar placas de rede e endereços desta máquina |
| GET | `/api/stun/settings` | `stun:read` | Ler configurações globais do STUN |
| PUT | `/api/stun/settings` | `stun:write` | Salvar configurações globais do STUN |
| POST | `/api/stun/test-hook` | Somente sessão de login | Chama o webhook ou executa o script uma vez com uma configuração (ainda não salva); retorna os valores das variáveis e a requisição e resposta ou a saída do script |

## Rede Tailscale

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/tailscale/logs` | `tailscale:read` | Ver logs de execução do módulo |
| GET | `/api/tailscale/logs/sources` | `tailscale:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/tailscale/logs/export` | `tailscale:read` | Exportar logs do módulo |
| GET | `/api/tailscale/logs/context` | `tailscale:read` | Ver o contexto de um log de módulo |
| GET | `/api/tailscale/logs/stats` | `tailscale:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/tailscale/logs/debug` | `tailscale:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/tailscale/logs/debug` | `tailscale:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/tailscale/logs/debug` | `tailscale:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/tailscale/logs` | `tailscale:write` | Limpar logs de execução do módulo |
| GET | `/api/tailscale/instances` | `tailscale:read` | Listar instância do Tailscale |
| POST | `/api/tailscale/instances` | `tailscale:write` | Adicionar uma instância do Tailscale |
| POST | `/api/tailscale/instances/{key}/copy` | `tailscale:write` | Duplicar instância do Tailscale |
| PUT | `/api/tailscale/instances/{key}` | `tailscale:write` | Modificar instância do Tailscale |
| DELETE | `/api/tailscale/instances/{key}` | `tailscale:write` | Excluir instância do Tailscale |
| PUT | `/api/tailscale/instances/{key}/enable` | `tailscale:write` | Ativar ou desativar instância do Tailscale |
| PUT | `/api/tailscale/instances-order` | `tailscale:write` | Reordenar instância do Tailscale |
| PUT | `/api/tailscale/instances-enable` | `tailscale:write` | Ativar ou desativar em lote: instância do Tailscale |
| POST | `/api/tailscale/instances-delete` | `tailscale:write` | Excluir em lote: instância do Tailscale |
| PUT | `/api/tailscale/instances-group` | `tailscale:write` | Definir o grupo de vários itens: instância do Tailscale |
| GET | `/api/tailscale/instances/{key}/secrets` | `tailscale:write` | Ver segredos em texto puro |
| GET | `/api/tailscale/status` | `tailscale:read` | Ver o estado de conexão de todas as instâncias do Tailscale |
| GET | `/api/tailscale/instances/{key}/status` | `tailscale:read` | Ver o estado de conexão de uma instância do Tailscale |
| POST | `/api/tailscale/instances/{key}/restart` | `tailscale:write` | Reiniciar uma instância do Tailscale |
| POST | `/api/tailscale/instances/{key}/logout` | `tailscale:write` | Sair do login de uma instância do Tailscale |
| GET | `/api/tailscale/instances/{key}/serve` | `tailscale:read` | Ver as regras de Serve / Funnel de uma instância e seu estado |
| PUT | `/api/tailscale/instances/{key}/serve` | `tailscale:write` | Salvar e aplicar as regras de Serve / Funnel de uma instância |
| GET | `/api/tailscale/instances/{key}/services` | `tailscale:read` | Ver os Tailscale Services hospedados por uma instância e seu estado |
| PUT | `/api/tailscale/instances/{key}/services` | `tailscale:write` | Salvar e aplicar os Tailscale Services hospedados por uma instância |
| POST | `/api/tailscale/instances/{key}/services/sync` | `tailscale:write` | Sincronizar novamente agora as definições de Services, incluindo as que não puderam ser excluídas |
| POST | `/api/tailscale/instances/{key}/services/{name}/claim` | `tailscale:write` | Assumir uma definição de Service existente com o mesmo nome; depois disso a instância a atualiza e a exclui junto com o Service |
| POST | `/api/tailscale/instances/{key}/services/{name}/keep-definition` | `tailscale:write` | Desistir de excluir uma definição de Service e mantê-la na tailnet |
| GET | `/api/tailscale/settings` | `tailscale:read` | Ler as configurações do programa Tailscale |
| PUT | `/api/tailscale/settings` | Somente sessão de login | Salvar as configurações do programa Tailscale |
| GET | `/api/tailscale/install` | `tailscale:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/tailscale/install` | `tailscale:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/tailscale/install/check` | `tailscale:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/tailscale/install/rollback` | `tailscale:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/tailscale/install` | `tailscale:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/tailscale/install/backups/{id}` | `tailscale:write` | Excluir uma versão anterior salva |
| POST | `/api/tailscale/reset` | `tailscale:write` | Restaurar as configurações padrão do módulo |

## Rede NetBird

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/netbird/logs` | `netbird:read` | Ver logs de execução do módulo |
| GET | `/api/netbird/logs/sources` | `netbird:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/netbird/logs/export` | `netbird:read` | Exportar logs do módulo |
| GET | `/api/netbird/logs/context` | `netbird:read` | Ver o contexto de um log de módulo |
| GET | `/api/netbird/logs/stats` | `netbird:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/netbird/logs/debug` | `netbird:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/netbird/logs/debug` | `netbird:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/netbird/logs/debug` | `netbird:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/netbird/logs` | `netbird:write` | Limpar logs de execução do módulo |
| GET | `/api/netbird/instances` | `netbird:read` | Listar Instância do NetBird |
| POST | `/api/netbird/instances` | `netbird:write` | Adicionar uma instância do NetBird |
| POST | `/api/netbird/instances/{key}/copy` | `netbird:write` | Duplicar Instância do NetBird |
| PUT | `/api/netbird/instances/{key}` | `netbird:write` | Modificar Instância do NetBird |
| DELETE | `/api/netbird/instances/{key}` | `netbird:write` | Excluir Instância do NetBird |
| PUT | `/api/netbird/instances/{key}/enable` | `netbird:write` | Ativar ou desativar Instância do NetBird |
| PUT | `/api/netbird/instances-order` | `netbird:write` | Reordenar Instância do NetBird |
| PUT | `/api/netbird/instances-enable` | `netbird:write` | Ativar ou desativar em lote: Instância do NetBird |
| POST | `/api/netbird/instances-delete` | `netbird:write` | Excluir em lote: Instância do NetBird |
| PUT | `/api/netbird/instances-group` | `netbird:write` | Definir o grupo de vários itens: Instância do NetBird |
| GET | `/api/netbird/instances/{key}/secrets` | `netbird:write` | Ver segredos em texto puro |
| GET | `/api/netbird/status` | `netbird:read` | Ver o status de conexão de todas as instâncias do NetBird |
| GET | `/api/netbird/instances/{key}/status` | `netbird:read` | Ver o status de conexão de uma instância do NetBird |
| POST | `/api/netbird/instances/{key}/restart` | `netbird:write` | Reiniciar uma instância do NetBird |
| POST | `/api/netbird/instances/{key}/logout` | `netbird:write` | Sair de uma instância do NetBird |
| GET | `/api/netbird/settings` | `netbird:read` | Ler as configurações do programa NetBird |
| PUT | `/api/netbird/settings` | Somente sessão de login | Salvar as configurações do programa NetBird |
| GET | `/api/netbird/install` | `netbird:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/netbird/install` | `netbird:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/netbird/install/check` | `netbird:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/netbird/install/rollback` | `netbird:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/netbird/install` | `netbird:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/netbird/install/backups/{id}` | `netbird:write` | Excluir uma versão anterior salva |
| POST | `/api/netbird/reset` | `netbird:write` | Restaurar as configurações padrão do módulo |

## Rede EasyTier

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/easytier/logs` | `easytier:read` | Ver logs de execução do módulo |
| GET | `/api/easytier/logs/sources` | `easytier:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/easytier/logs/export` | `easytier:read` | Exportar logs do módulo |
| GET | `/api/easytier/logs/context` | `easytier:read` | Ver o contexto de um log de módulo |
| GET | `/api/easytier/logs/stats` | `easytier:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/easytier/logs/debug` | `easytier:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/easytier/logs/debug` | `easytier:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/easytier/logs/debug` | `easytier:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/easytier/logs` | `easytier:write` | Limpar logs de execução do módulo |
| GET | `/api/easytier/instances` | `easytier:read` | Listar Instância do EasyTier |
| POST | `/api/easytier/instances` | `easytier:write` | Adicionar uma instância do EasyTier |
| POST | `/api/easytier/instances/{key}/copy` | `easytier:write` | Duplicar Instância do EasyTier |
| PUT | `/api/easytier/instances/{key}` | `easytier:write` | Modificar Instância do EasyTier |
| DELETE | `/api/easytier/instances/{key}` | `easytier:write` | Excluir Instância do EasyTier |
| PUT | `/api/easytier/instances/{key}/enable` | `easytier:write` | Ativar ou desativar Instância do EasyTier |
| PUT | `/api/easytier/instances-order` | `easytier:write` | Reordenar Instância do EasyTier |
| PUT | `/api/easytier/instances-enable` | `easytier:write` | Ativar ou desativar em lote: Instância do EasyTier |
| POST | `/api/easytier/instances-delete` | `easytier:write` | Excluir em lote: Instância do EasyTier |
| PUT | `/api/easytier/instances-group` | `easytier:write` | Definir o grupo de vários itens: Instância do EasyTier |
| GET | `/api/easytier/instances/{key}/secrets` | `easytier:write` | Ver segredos em texto puro |
| GET | `/api/easytier/status` | `easytier:read` | Ver o status de execução de todas as instâncias do EasyTier |
| GET | `/api/easytier/instances/{key}/status` | `easytier:read` | Ver o status de execução de uma instância do EasyTier |
| POST | `/api/easytier/instances/{key}/restart` | `easytier:write` | Reiniciar uma instância do EasyTier |
| GET | `/api/easytier/settings` | `easytier:read` | Ler as configurações do programa EasyTier |
| PUT | `/api/easytier/settings` | Somente sessão de login | Salvar as configurações do programa EasyTier |
| GET | `/api/easytier/install` | `easytier:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/easytier/install` | `easytier:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/easytier/install/check` | `easytier:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/easytier/install/rollback` | `easytier:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/easytier/install` | `easytier:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/easytier/install/backups/{id}` | `easytier:write` | Excluir uma versão anterior salva |
| POST | `/api/easytier/reset` | `easytier:write` | Restaurar as configurações padrão do módulo |

## Rede WireGuard

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/wireguard/logs` | `wireguard:read` | Ver logs de execução do módulo |
| GET | `/api/wireguard/logs/sources` | `wireguard:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/wireguard/logs/export` | `wireguard:read` | Exportar logs do módulo |
| GET | `/api/wireguard/logs/context` | `wireguard:read` | Ver o contexto de um log de módulo |
| GET | `/api/wireguard/logs/stats` | `wireguard:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/wireguard/logs/debug` | `wireguard:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/wireguard/logs/debug` | `wireguard:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/wireguard/logs/debug` | `wireguard:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/wireguard/logs` | `wireguard:write` | Limpar logs de execução do módulo |
| GET | `/api/wireguard/instances` | `wireguard:read` | Listar Interface WireGuard |
| POST | `/api/wireguard/instances` | `wireguard:write` | Adicionar interface WireGuard |
| POST | `/api/wireguard/instances/{key}/copy` | `wireguard:write` | Duplicar Interface WireGuard |
| PUT | `/api/wireguard/instances/{key}` | `wireguard:write` | Modificar Interface WireGuard |
| DELETE | `/api/wireguard/instances/{key}` | `wireguard:write` | Excluir Interface WireGuard |
| PUT | `/api/wireguard/instances/{key}/enable` | `wireguard:write` | Ativar ou desativar Interface WireGuard |
| PUT | `/api/wireguard/instances-order` | `wireguard:write` | Reordenar Interface WireGuard |
| PUT | `/api/wireguard/instances-enable` | `wireguard:write` | Ativar ou desativar em lote: Interface WireGuard |
| POST | `/api/wireguard/instances-delete` | `wireguard:write` | Excluir em lote: Interface WireGuard |
| PUT | `/api/wireguard/instances-group` | `wireguard:write` | Definir o grupo de vários itens: Interface WireGuard |
| GET | `/api/wireguard/instances/{key}/secrets` | `wireguard:write` | Ver segredos em texto puro |
| GET | `/api/wireguard/status` | `wireguard:read` | Ver o estado de execução de todas as interfaces WireGuard |
| GET | `/api/wireguard/instances/{key}/status` | `wireguard:read` | Ver o estado de execução de uma interface WireGuard |
| POST | `/api/wireguard/instances/{key}/restart` | `wireguard:write` | Recriar interface WireGuard |
| GET | `/api/wireguard/instances/{key}/peers/{peer}/config` | `wireguard:write` | Exportar o arquivo de configuração do peer |
| POST | `/api/wireguard/keypair` | `wireguard:write` | Gerar par de chaves WireGuard |
| POST | `/api/wireguard/psk` | `wireguard:write` | Gerar chave pré-compartilhada |
| POST | `/api/wireguard/reset` | `wireguard:write` | Restaurar as configurações padrão do módulo |

## Travessia de rede interna frp

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/frp/logs` | `frp:read` | Ver logs de execução do módulo |
| GET | `/api/frp/logs/sources` | `frp:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/frp/logs/export` | `frp:read` | Exportar logs do módulo |
| GET | `/api/frp/logs/context` | `frp:read` | Ver o contexto de um log de módulo |
| GET | `/api/frp/logs/stats` | `frp:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/frp/logs/debug` | `frp:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/frp/logs/debug` | `frp:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/frp/logs/debug` | `frp:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/frp/logs` | `frp:write` | Limpar logs de execução do módulo |
| GET | `/api/frp/clients` | `frp:read` | Listar Cliente frp |
| POST | `/api/frp/clients` | `frp:write` | Adicionar Cliente frp |
| POST | `/api/frp/clients/{key}/copy` | `frp:write` | Duplicar Cliente frp |
| PUT | `/api/frp/clients/{key}` | `frp:write` | Modificar Cliente frp |
| DELETE | `/api/frp/clients/{key}` | `frp:write` | Excluir Cliente frp |
| PUT | `/api/frp/clients/{key}/enable` | `frp:write` | Ativar ou desativar Cliente frp |
| PUT | `/api/frp/clients-order` | `frp:write` | Reordenar Cliente frp |
| PUT | `/api/frp/clients-enable` | `frp:write` | Ativar ou desativar em lote: Cliente frp |
| POST | `/api/frp/clients-delete` | `frp:write` | Excluir em lote: Cliente frp |
| PUT | `/api/frp/clients-group` | `frp:write` | Definir o grupo de vários itens: Cliente frp |
| GET | `/api/frp/clients/{key}/secrets` | `frp:write` | Ver segredos em texto puro |
| GET | `/api/frp/servers` | `frp:read` | Listar Servidor frp |
| POST | `/api/frp/servers` | `frp:write` | Adicionar Servidor frp |
| POST | `/api/frp/servers/{key}/copy` | `frp:write` | Duplicar Servidor frp |
| PUT | `/api/frp/servers/{key}` | `frp:write` | Modificar Servidor frp |
| DELETE | `/api/frp/servers/{key}` | `frp:write` | Excluir Servidor frp |
| PUT | `/api/frp/servers/{key}/enable` | `frp:write` | Ativar ou desativar Servidor frp |
| PUT | `/api/frp/servers-order` | `frp:write` | Reordenar Servidor frp |
| PUT | `/api/frp/servers-enable` | `frp:write` | Ativar ou desativar em lote: Servidor frp |
| POST | `/api/frp/servers-delete` | `frp:write` | Excluir em lote: Servidor frp |
| PUT | `/api/frp/servers-group` | `frp:write` | Definir o grupo de vários itens: Servidor frp |
| GET | `/api/frp/servers/{key}/secrets` | `frp:write` | Ver segredos em texto puro |
| GET | `/api/frp/proxies` | `frp:read` | Listar proxies do frp |
| POST | `/api/frp/proxies` | `frp:write` | Adicionar proxies do frp |
| POST | `/api/frp/proxies/{key}/copy` | `frp:write` | Duplicar proxies do frp |
| PUT | `/api/frp/proxies/{key}` | `frp:write` | Modificar proxies do frp |
| DELETE | `/api/frp/proxies/{key}` | `frp:write` | Excluir proxies do frp |
| PUT | `/api/frp/proxies/{key}/enable` | `frp:write` | Ativar ou desativar proxies do frp |
| PUT | `/api/frp/proxies-order` | `frp:write` | Reordenar proxies do frp |
| PUT | `/api/frp/proxies-enable` | `frp:write` | Ativar ou desativar em lote: proxies do frp |
| POST | `/api/frp/proxies-delete` | `frp:write` | Excluir em lote: proxies do frp |
| PUT | `/api/frp/proxies-group` | `frp:write` | Definir o grupo de vários itens: proxies do frp |
| GET | `/api/frp/proxies/{key}/secrets` | `frp:write` | Ver segredos em texto puro |
| POST | `/api/frp/import` | `frp:write` | Importar configuração existente de frpc / frps (suporta ini antigo e toml novo); com apply igual a false apenas pré-visualiza |
| GET | `/api/frp/status` | `frp:read` | Ler o status de todas as instâncias ativadas (status dos proxies do frpc e resumo do frps) |
| GET | `/api/frp/servers/{key}/status` | `frp:read` | Ler os proxies, clientes e origens de conexão de uma instância frps |
| GET | `/api/frp/install` | `frp:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/frp/install` | `frp:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/frp/install/check` | `frp:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/frp/install/rollback` | `frp:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/frp/install` | `frp:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/frp/install/backups/{id}` | `frp:write` | Excluir uma versão anterior salva |
| POST | `/api/frp/clients/{key}/restart` | `frp:write` | Reiniciar instância do frpc |
| POST | `/api/frp/servers/{key}/restart` | `frp:write` | Reiniciar instância do frps |
| GET | `/api/frp/settings` | `frp:read` | Obter caminhos e versões dos programas |
| PUT | `/api/frp/settings` | `frp:write` | Salvar caminhos dos programas |
| POST | `/api/frp/reset` | `frp:write` | Restaurar as configurações padrão do módulo |

## Túnel Cloudflare

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/cloudflared/logs` | `cloudflared:read` | Ver logs de execução do módulo |
| GET | `/api/cloudflared/logs/sources` | `cloudflared:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/cloudflared/logs/export` | `cloudflared:read` | Exportar logs do módulo |
| GET | `/api/cloudflared/logs/context` | `cloudflared:read` | Ver o contexto de um log de módulo |
| GET | `/api/cloudflared/logs/stats` | `cloudflared:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/cloudflared/logs/debug` | `cloudflared:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/cloudflared/logs/debug` | `cloudflared:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/cloudflared/logs/debug` | `cloudflared:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/cloudflared/logs` | `cloudflared:write` | Limpar logs de execução do módulo |
| GET | `/api/cloudflared/tunnels` | `cloudflared:read` | Listar Túnel Cloudflare |
| POST | `/api/cloudflared/tunnels` | `cloudflared:write` | Adicionar Túnel Cloudflare |
| POST | `/api/cloudflared/tunnels/{key}/copy` | `cloudflared:write` | Duplicar Túnel Cloudflare |
| PUT | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Modificar Túnel Cloudflare |
| DELETE | `/api/cloudflared/tunnels/{key}` | `cloudflared:write` | Excluir Túnel Cloudflare |
| PUT | `/api/cloudflared/tunnels/{key}/enable` | `cloudflared:write` | Ativar ou desativar Túnel Cloudflare |
| PUT | `/api/cloudflared/tunnels-order` | `cloudflared:write` | Reordenar Túnel Cloudflare |
| PUT | `/api/cloudflared/tunnels-enable` | `cloudflared:write` | Ativar ou desativar em lote: Túnel Cloudflare |
| POST | `/api/cloudflared/tunnels-delete` | `cloudflared:write` | Excluir em lote: Túnel Cloudflare |
| PUT | `/api/cloudflared/tunnels-group` | `cloudflared:write` | Definir o grupo de vários itens: Túnel Cloudflare |
| GET | `/api/cloudflared/tunnels/{key}/secrets` | `cloudflared:write` | Ver segredos em texto puro |
| POST | `/api/cloudflared/tunnels/{key}/restart` | `cloudflared:write` | Reiniciar um túnel Cloudflare |
| GET | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:read` | Ler as rotas de um túnel com token |
| PUT | `/api/cloudflared/tunnels/{key}/ingress` | `cloudflared:write` | Salvar as rotas de um túnel com token |
| GET | `/api/cloudflared/settings` | `cloudflared:read` | Ler configurações do túnel Cloudflare |
| PUT | `/api/cloudflared/settings` | `cloudflared:write` | Salvar configurações do túnel Cloudflare |
| GET | `/api/cloudflared/install` | `cloudflared:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/cloudflared/install` | `cloudflared:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/cloudflared/install/check` | `cloudflared:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/cloudflared/install/rollback` | `cloudflared:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/cloudflared/install` | `cloudflared:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/cloudflared/install/backups/{id}` | `cloudflared:write` | Excluir uma versão anterior salva |
| POST | `/api/cloudflared/reset` | `cloudflared:write` | Restaurar as configurações padrão do módulo |

## Certificado SSL

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/ssl/logs` | `ssl:read` | Ver logs de execução do módulo |
| GET | `/api/ssl/logs/sources` | `ssl:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/ssl/logs/export` | `ssl:read` | Exportar logs do módulo |
| GET | `/api/ssl/logs/context` | `ssl:read` | Ver o contexto de um log de módulo |
| GET | `/api/ssl/logs/stats` | `ssl:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/ssl/logs/debug` | `ssl:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/ssl/logs/debug` | `ssl:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/ssl/logs/debug` | `ssl:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/ssl/logs` | `ssl:write` | Limpar logs de execução do módulo |
| GET | `/api/ssl/certs` | `ssl:read` | Listar Certificado |
| POST | `/api/ssl/certs` | `ssl:write` | Adicionar Certificado |
| POST | `/api/ssl/certs/{key}/copy` | `ssl:write` | Duplicar Certificado |
| PUT | `/api/ssl/certs/{key}` | `ssl:write` | Modificar Certificado |
| DELETE | `/api/ssl/certs/{key}` | `ssl:write` | Excluir Certificado |
| PUT | `/api/ssl/certs/{key}/enable` | `ssl:write` | Ativar ou desativar Certificado |
| PUT | `/api/ssl/certs-order` | `ssl:write` | Reordenar Certificado |
| PUT | `/api/ssl/certs-enable` | `ssl:write` | Ativar ou desativar em lote: Certificado |
| POST | `/api/ssl/certs-delete` | `ssl:write` | Excluir em lote: Certificado |
| PUT | `/api/ssl/certs-group` | `ssl:write` | Definir o grupo de vários itens: Certificado |
| GET | `/api/ssl/certs/{key}/secrets` | `ssl:write` | Ver segredos em texto puro |
| POST | `/api/ssl/certs/{key}/renew` | `ssl:write` | Emitir ou renovar o certificado imediatamente |
| GET | `/api/ssl/certs/{key}/download` | `ssl:write` | Baixar certificado e chave privada |
| POST | `/api/ssl/certs/{key}/deploy` | `ssl:write` | Implantar um certificado agora |
| POST | `/api/ssl/test-script` | `ssl:write` | Executa uma vez o script de mudança de certificado com as configurações de mapeamento (ainda não salvas); retorna os valores das variáveis, o código de saída e a saída |
| GET | `/api/ssl/deploy-targets` | `ssl:read` | Listar destinos de implantação disponíveis |
| GET | `/api/ssl/fnos-certs` | `ssl:read` | Listar certificados do sistema fnOS |
| GET | `/api/ssl/providers` | `ssl:read` | Listar provedores de validação DNS suportados |
| GET | `/api/ssl/settings` | `ssl:read` | Ler configurações globais de certificados |
| PUT | `/api/ssl/settings` | `ssl:write` | Salvar configurações globais de certificados |

## Firewall WAF

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/waf/logs` | `waf:read` | Ver logs de execução do módulo |
| GET | `/api/waf/logs/sources` | `waf:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/waf/logs/export` | `waf:read` | Exportar logs do módulo |
| GET | `/api/waf/logs/context` | `waf:read` | Ver o contexto de um log de módulo |
| GET | `/api/waf/logs/stats` | `waf:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/waf/logs/debug` | `waf:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/waf/logs/debug` | `waf:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/waf/logs/debug` | `waf:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/waf/logs` | `waf:write` | Limpar logs de execução do módulo |
| GET | `/api/waf/instances` | `waf:read` | Listar Instância WAF |
| POST | `/api/waf/instances` | `waf:write` | Adicionar Instância WAF |
| POST | `/api/waf/instances/{key}/copy` | `waf:write` | Duplicar Instância WAF |
| PUT | `/api/waf/instances/{key}` | `waf:write` | Modificar Instância WAF |
| DELETE | `/api/waf/instances/{key}` | `waf:write` | Excluir Instância WAF |
| PUT | `/api/waf/instances/{key}/enable` | `waf:write` | Ativar ou desativar Instância WAF |
| PUT | `/api/waf/instances-order` | `waf:write` | Reordenar Instância WAF |
| PUT | `/api/waf/instances-enable` | `waf:write` | Ativar ou desativar em lote: Instância WAF |
| POST | `/api/waf/instances-delete` | `waf:write` | Excluir em lote: Instância WAF |
| PUT | `/api/waf/instances-group` | `waf:write` | Definir o grupo de vários itens: Instância WAF |
| POST | `/api/waf/safeline/test` | `waf:write` | Testar o mecanismo de detecção SafeLine |
| GET | `/api/waf/crs` | `waf:read` | Listar arquivos de regras OWASP CRS |
| GET | `/api/waf/crs/{file}` | `waf:read` | Ler um arquivo de regras CRS |

## Serviço web

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/webservice/logs` | `webservice:read` | Ver logs de execução do módulo |
| GET | `/api/webservice/logs/sources` | `webservice:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/webservice/logs/export` | `webservice:read` | Exportar logs do módulo |
| GET | `/api/webservice/logs/context` | `webservice:read` | Ver o contexto de um log de módulo |
| GET | `/api/webservice/logs/stats` | `webservice:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/webservice/logs/debug` | `webservice:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/webservice/logs/debug` | `webservice:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/webservice/logs/debug` | `webservice:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/webservice/logs` | `webservice:write` | Limpar logs de execução do módulo |
| GET | `/api/webservice/listeners` | `webservice:read` | Listar Escuta do serviço web |
| POST | `/api/webservice/listeners` | `webservice:write` | Adicionar Escuta do serviço web |
| POST | `/api/webservice/listeners/{key}/copy` | `webservice:write` | Duplicar Escuta do serviço web |
| PUT | `/api/webservice/listeners/{key}` | `webservice:write` | Modificar Escuta do serviço web |
| DELETE | `/api/webservice/listeners/{key}` | `webservice:write` | Excluir Escuta do serviço web |
| PUT | `/api/webservice/listeners/{key}/enable` | `webservice:write` | Ativar ou desativar Escuta do serviço web |
| PUT | `/api/webservice/listeners-order` | `webservice:write` | Reordenar Escuta do serviço web |
| PUT | `/api/webservice/listeners-enable` | `webservice:write` | Ativar ou desativar em lote: Escuta do serviço web |
| POST | `/api/webservice/listeners-delete` | `webservice:write` | Excluir em lote: Escuta do serviço web |
| GET | `/api/webservice/iplists` | `webservice:read` | Listar as listas de IP assinadas |
| POST | `/api/webservice/iplists` | `webservice:write` | Adicionar Lista de IP assinada |
| POST | `/api/webservice/iplists/{key}/copy` | `webservice:write` | Duplicar Lista de IP assinada |
| PUT | `/api/webservice/iplists/{key}` | `webservice:write` | Modificar Lista de IP assinada |
| DELETE | `/api/webservice/iplists/{key}` | `webservice:write` | Excluir Lista de IP assinada |
| PUT | `/api/webservice/iplists/{key}/enable` | `webservice:write` | Ativar ou desativar Lista de IP assinada |
| PUT | `/api/webservice/iplists-order` | `webservice:write` | Reordenar Lista de IP assinada |
| PUT | `/api/webservice/iplists-enable` | `webservice:write` | Ativar ou desativar em lote: Lista de IP assinada |
| POST | `/api/webservice/iplists-delete` | `webservice:write` | Excluir em lote: Lista de IP assinada |
| POST | `/api/webservice/iplists/{key}/refresh` | `webservice:write` | Atualizar agora uma lista de IP assinada |
| GET | `/api/webservice/errorpages` | `webservice:read` | Lista de páginas de erro personalizadas (sem o conteúdo das páginas) |
| POST | `/api/webservice/errorpages` | `webservice:write` | Adicionar uma página de erro personalizada: a página enviada é higienizada antes de ser salva; para página de arquivo, verifica-se se o arquivo está disponível |
| GET | `/api/webservice/errorpages/{key}` | `webservice:read` | Ler uma página de erro personalizada (incluindo o conteúdo da página) |
| PUT | `/api/webservice/errorpages/{key}` | `webservice:write` | Modificar uma página de erro personalizada |
| DELETE | `/api/webservice/errorpages/{key}` | `webservice:write` | Excluir uma página de erro personalizada (recusado enquanto sites ainda a usarem) |
| POST | `/api/webservice/errorpages/check` | `webservice:write` | Verifica a segurança e a usabilidade de uma página e gera uma prévia, sem salvar |
| GET | `/api/webservice/errorpages/styles` | `webservice:read` | Prévia do estilo padrão e de todos os estilos integrados; ?code= define o código de status (padrão 502) |
| GET | `/api/webservice/errorpages/{key}/preview` | `webservice:read` | Prévia de uma página de erro personalizada; ?code= define o código de status (padrão 502) |
| GET | `/api/webservice/panels` | `webservice:read` | Listar Painéis de navegação |
| POST | `/api/webservice/panels` | `webservice:write` | Adicionar Painéis de navegação |
| POST | `/api/webservice/panels/{key}/copy` | `webservice:write` | Duplicar Painéis de navegação |
| PUT | `/api/webservice/panels/{key}` | `webservice:write` | Modificar Painéis de navegação |
| DELETE | `/api/webservice/panels/{key}` | `webservice:write` | Excluir Painéis de navegação |
| PUT | `/api/webservice/panels/{key}/enable` | `webservice:write` | Ativar ou desativar Painéis de navegação |
| PUT | `/api/webservice/panels-order` | `webservice:write` | Reordenar Painéis de navegação |
| PUT | `/api/webservice/panels-enable` | `webservice:write` | Ativar ou desativar em lote: Painéis de navegação |
| POST | `/api/webservice/panels-delete` | `webservice:write` | Excluir em lote: Painéis de navegação |
| PUT | `/api/webservice/panels-group` | `webservice:write` | Definir o grupo de vários itens: Painéis de navegação |
| POST | `/api/webservice/panels/preview` | `webservice:write` | Prévia do painel de navegação |
| GET | `/api/webservice/panels/icons` | `webservice:read` | Ícones embutidos dos painéis de navegação |
| POST | `/api/webservice/panels/sunpanel` | `webservice:write` | Converter configuração do Sun-Panel |
| POST | `/api/webservice/panels/favicon` | `webservice:write` | Obtém o ícone de um site a partir dos endereços do link: tenta cada endereço em ordem, lê os ícones declarados na página e no Web App Manifest, recorre a /favicon.ico e retorna uma imagem data:image sem salvar. Os endereços devem ser http/https e sem variáveis |
| GET | `/api/webservice/maintenance` | `webservice:read` | Listar Planos de manutenção |
| POST | `/api/webservice/maintenance` | `webservice:write` | Adicionar Planos de manutenção |
| POST | `/api/webservice/maintenance/{key}/copy` | `webservice:write` | Duplicar Planos de manutenção |
| PUT | `/api/webservice/maintenance/{key}` | `webservice:write` | Modificar Planos de manutenção |
| DELETE | `/api/webservice/maintenance/{key}` | `webservice:write` | Excluir Planos de manutenção |
| PUT | `/api/webservice/maintenance/{key}/enable` | `webservice:write` | Ativar ou desativar Planos de manutenção |
| PUT | `/api/webservice/maintenance-order` | `webservice:write` | Reordenar Planos de manutenção |
| PUT | `/api/webservice/maintenance-enable` | `webservice:write` | Ativar ou desativar em lote: Planos de manutenção |
| POST | `/api/webservice/maintenance-delete` | `webservice:write` | Excluir em lote: Planos de manutenção |
| GET | `/api/webservice/users` | `webservice:read` | Ler usuários compartilhados e provedor de identidade OIDC |
| PUT | `/api/webservice/users` | `webservice:write` | Salvar usuários compartilhados e provedor de identidade OIDC, configurar sites em lote |
| DELETE | `/api/webservice/users/{id}/passkeys/{cred}` | `webservice:write` | Exclui uma Passkey de um usuário compartilhado (id é o ID do usuário compartilhado, cred é o ID da Passkey); as Passkeys só podem ser registradas pelos próprios usuários e os administradores só podem excluí-las, por exemplo ao perder um dispositivo |
| POST | `/api/webservice/sites/batch` | `webservice:write` | Operações em lote de sites: ativar, desativar, excluir, adicionar, remover ou substituir domínios, alterar algumas opções ou mover para outro listener; só é salvo se todos os sites passarem na validação e nada muda se algum falhar |
| GET | `/api/webservice/cache` | `webservice:read` | Número de entradas e tamanho do cache de respostas do site (?listener=&site=) |
| POST | `/api/webservice/cache/purge` | `webservice:write` | Limpa o cache de respostas do site: deixe path vazio para limpar tudo; caso contrário, apenas as entradas cujo caminho corresponda (mesma sintaxe dos caminhos das regras de cache, suporta *) |
| POST | `/api/webservice/listeners/{key}/ech/rotate` | `webservice:write` | Gira a chave ECH do listener: a nova chave vale imediatamente e a anterior continua descriptografando; retorna a visão do listener, em que ech.configList é a nova configuração a publicar no registro HTTPS |
| POST | `/api/webservice/import/nginx` | `webservice:write` | Importar configuração do nginx |
| GET | `/api/webservice/settings` | `webservice:read` | Ler configurações globais do serviço web |
| GET | `/api/webservice/settings/secrets/totp` | `webservice:write` | Ver segredos TOTP dos usuários compartilhados em texto puro (por nome de usuário) |
| GET | `/api/webservice/settings/secrets/oauth` | `webservice:write` | Ver Client Secrets dos logins de terceiros em texto puro (por identificador do método) |
| GET | `/api/webservice/settings/secrets/marker` | `webservice:write` | Ver a chave da marca de autenticação em texto puro (authMarkerKey) |
| POST | `/api/webservice/totp-secret` | `webservice:write` | Gerar nova chave TOTP para um usuário compartilhado (não salva; vale após salvar as configurações) |
| PUT | `/api/webservice/settings` | `webservice:write` | Salvar configurações globais do serviço web |
| GET | `/api/webservice/stats` | `webservice:read` | Estatísticas por minuto do site (?listener=&site=&minutes=) |
| GET | `/api/webservice/metrics` | `webservice:read` | Métricas em formato de texto do Prometheus |
| GET | `/api/webservice/topology` | `webservice:read` | Instantâneo da topologia dos Serviços Web |
| GET | `/api/webservice/route-match` | `webservice:read` | Teste de correspondência de rota de uma requisição: dado um endereço de acesso (?url=&method=&listener=&ip=), retorna o listener, o site, a regra de caminho e o motivo pelos quais a requisição entraria; o resultado vem dos listeners em execução e coincide com o tratamento real, e as etapas que dependem do endereço do visitante, do estado de login etc. são marcadas como decididas em tempo de execução |
| GET | `/api/webservice/cert-impact` | `webservice:read,ssl:read` | Impacto da mudança de certificado (?cert=key do certificado): lista os domínios de sites atendidos por HTTPS com esse certificado e os certificados que o handshake usaria após excluí-lo ou desativá-lo (vazio se não houver substituto) |
| GET | `/api/webservice/site-templates` | `webservice:read` | Usa um site existente como modelo: lista as configurações que um site de proxy reverso pode reaproveitar (site, com a mesma estrutura da configuração do site), sem a key, o nome, os domínios, os backends, as observações, as contas e senhas, os links de compartilhamento, os backends por caminho, a distribuição por usuário, o proxy de saída, o ícone do site e a entrada "Liberar após login"; omitted são os campos que o site define mas o modelo não inclui |
| GET | `/api/webservice/visitors` | `webservice:read` | Lista da auditoria de visitantes |
| GET | `/api/webservice/visitors/detail` | `webservice:read` | Registro de auditoria de um visitante |
| POST | `/api/webservice/visitors/delete` | `webservice:write` | Excluir registros da auditoria de visitantes |
| GET | `/api/webservice/visitors/settings` | `webservice:read` | Ler as configurações e o estado do armazenamento da auditoria de visitantes |
| PUT | `/api/webservice/visitors/settings` | `webservice:write` | Salvar as configurações da auditoria de visitantes |
| GET | `/api/webservice/topology/replay` | `webservice:read` | Visão geral do replay da topologia |
| GET | `/api/webservice/topology/replay/frame` | `webservice:read` | Instantâneo do replay da topologia em um momento |
| PUT | `/api/webservice/topology/replay/settings` | `webservice:write` | Alterar as configurações do replay da topologia |
| GET | `/api/webservice/loginpage` | `webservice:read` | Ler a aparência das páginas de autenticação web (login, alteração de senha, gerenciamento de Passkey) e a lista de estilos integrados |
| PUT | `/api/webservice/loginpage` | `webservice:write` | Salvar a aparência das páginas de autenticação web: estilo, cor principal, imagem de fundo, logotipo, título, descrição, marca no rodapé e CSS personalizado |
| POST | `/api/webservice/loginpage/preview` | `webservice:write` | Gerar prévias da página de login para uma aparência (mesmo não salva); se styles estiver vazio, são gerados o estilo padrão e todos os estilos integrados |
| POST | `/api/webservice/diagnose` | `webservice:write` | Verificação do site |
| GET | `/api/webservice/connections` | `webservice:read` | Requisições em andamento e requisições longas encerradas recentemente de um site (?listener=&site=&q=) |
| POST | `/api/webservice/connections/close` | `webservice:write` | Encerrar uma solicitação em andamento em um site, bloqueando opcionalmente o endereço de origem (banSeconds -1 significa permanente) |
| GET | `/api/webservice/bans` | `webservice:read` | IPs atualmente bloqueados |
| POST | `/api/webservice/bans` | `webservice:write` | Bloquear manualmente um IP (seconds: 0 significa 24 horas, -1 significa permanente) |
| DELETE | `/api/webservice/bans` | `webservice:write` | Desbloquear (body é {"key": endereço}) |
| GET | `/api/webservice/geoip` | `webservice:read` | Status do banco de dados GeoIP |
| POST | `/api/webservice/geoip/upload` | `webservice:write` | Enviar banco de dados GeoIP (campo multipart file, .mmdb) |
| POST | `/api/webservice/geoip/download` | `webservice:write` | Baixar o banco de dados GeoIP (.mmdb) a partir de um endereço |
| DELETE | `/api/webservice/geoip` | `webservice:write` | Remover banco de dados GeoIP |
| GET | `/api/webservice/geoip/asn` | `webservice:read` | Status do banco de dados ASN |
| GET | `/api/webservice/geoip/asn/search` | `webservice:read` | Pesquisar todos os números ASN e organizações no banco ASN carregado (?q=termo&ids=lista&limit=50) |
| POST | `/api/webservice/geoip/asn/upload` | `webservice:write` | Enviar banco de dados ASN (campo multipart file, .mmdb) |
| POST | `/api/webservice/geoip/asn/download` | `webservice:write` | Baixar banco de dados ASN (.mmdb) de uma URL |
| DELETE | `/api/webservice/geoip/asn` | `webservice:write` | Remover banco de dados ASN |

## Prevenção de intrusão

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/guard/logs` | `guard:read` | Ver logs de execução do módulo |
| GET | `/api/guard/logs/sources` | `guard:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/guard/logs/export` | `guard:read` | Exportar logs do módulo |
| GET | `/api/guard/logs/context` | `guard:read` | Ver o contexto de um log de módulo |
| GET | `/api/guard/logs/stats` | `guard:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/guard/logs/debug` | `guard:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/guard/logs/debug` | `guard:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/guard/logs/debug` | `guard:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/guard/logs` | `guard:write` | Limpar logs de execução do módulo |
| GET | `/api/guard/jails` | `guard:read` | Listar regra de prevenção de intrusões |
| POST | `/api/guard/jails` | `guard:write` | Adicionar regra de prevenção de intrusões |
| POST | `/api/guard/jails/{key}/copy` | `guard:write` | Duplicar regra de prevenção de intrusões |
| PUT | `/api/guard/jails/{key}` | `guard:write` | Modificar regra de prevenção de intrusões |
| DELETE | `/api/guard/jails/{key}` | `guard:write` | Excluir regra de prevenção de intrusões |
| PUT | `/api/guard/jails/{key}/enable` | `guard:write` | Ativar ou desativar regra de prevenção de intrusões |
| PUT | `/api/guard/jails-order` | `guard:write` | Reordenar regra de prevenção de intrusões |
| PUT | `/api/guard/jails-enable` | `guard:write` | Ativar ou desativar em lote: regra de prevenção de intrusões |
| POST | `/api/guard/jails-delete` | `guard:write` | Excluir em lote: regra de prevenção de intrusões |
| PUT | `/api/guard/jails-group` | `guard:write` | Definir o grupo de vários itens: regra de prevenção de intrusões |
| GET | `/api/guard/presets` | `guard:read` | Modelos de regras para serviços comuns |
| POST | `/api/guard/jails/test` | `guard:write` | Testar uma regra de log com exemplos |
| GET | `/api/guard/status` | `guard:read` | Status da sincronização do firewall e ambiente |
| GET | `/api/guard/settings` | `guard:read` | Configurações globais |
| PUT | `/api/guard/settings` | `guard:write` | Alterar configurações globais |
| GET | `/api/guard/bans` | `guard:read` | IPs bloqueados no momento |
| POST | `/api/guard/bans` | `guard:write` | Bloquear manualmente um IP ou rede (seconds: 0 usa a duração padrão, -1 significa permanente) |
| DELETE | `/api/guard/bans` | `guard:write` | Desbloquear (body é {"key": endereço}) |
| GET | `/api/guard/firewall/rules` | `guard:read` | Regras que o Gately gravou no firewall do sistema (texto) |

## Port knocking

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/knock/logs` | `knock:read` | Ver logs de execução do módulo |
| GET | `/api/knock/logs/sources` | `knock:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/knock/logs/export` | `knock:read` | Exportar logs do módulo |
| GET | `/api/knock/logs/context` | `knock:read` | Ver o contexto de um log de módulo |
| GET | `/api/knock/logs/stats` | `knock:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/knock/logs/debug` | `knock:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/knock/logs/debug` | `knock:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/knock/logs/debug` | `knock:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/knock/logs` | `knock:write` | Limpar logs de execução do módulo |
| GET | `/api/knock/rules` | `knock:read` | Listar Regras de port knocking |
| POST | `/api/knock/rules` | `knock:write` | Adicionar Regras de port knocking |
| POST | `/api/knock/rules/{key}/copy` | `knock:write` | Duplicar Regras de port knocking |
| PUT | `/api/knock/rules/{key}` | `knock:write` | Modificar Regras de port knocking |
| DELETE | `/api/knock/rules/{key}` | `knock:write` | Excluir Regras de port knocking |
| PUT | `/api/knock/rules/{key}/enable` | `knock:write` | Ativar ou desativar Regras de port knocking |
| PUT | `/api/knock/rules-order` | `knock:write` | Reordenar Regras de port knocking |
| PUT | `/api/knock/rules-enable` | `knock:write` | Ativar ou desativar em lote: Regras de port knocking |
| POST | `/api/knock/rules-delete` | `knock:write` | Excluir em lote: Regras de port knocking |
| PUT | `/api/knock/rules-group` | `knock:write` | Definir o grupo de vários itens: Regras de port knocking |
| GET | `/api/knock/rules/{key}/secrets` | `knock:write` | Ver segredos em texto puro |
| GET | `/api/knock/settings` | `knock:read` | Configurações globais |
| PUT | `/api/knock/settings` | `knock:write` | Alterar configurações globais |
| GET | `/api/knock/status` | `knock:read` | Escuta, estado do bloqueio por firewall e autorizações atualmente válidas |
| DELETE | `/api/knock/grants` | `knock:write` | Revogar liberação (body é {"addr": endereço, "rule": chave da regra}; deixe rule vazio para revogar todas as liberações desse endereço; escreva o endereço de uma liberação de rede como endereço/comprimento do prefixo) |
| GET | `/api/knock/firewall/rules` | `knock:read` | Regras de bloqueio que o Gately gravou no firewall do sistema (texto) |

## Wake-on-LAN

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/wol/logs` | `wol:read` | Ver logs de execução do módulo |
| GET | `/api/wol/logs/sources` | `wol:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/wol/logs/export` | `wol:read` | Exportar logs do módulo |
| GET | `/api/wol/logs/context` | `wol:read` | Ver o contexto de um log de módulo |
| GET | `/api/wol/logs/stats` | `wol:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/wol/logs/debug` | `wol:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/wol/logs/debug` | `wol:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/wol/logs/debug` | `wol:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/wol/logs` | `wol:write` | Limpar logs de execução do módulo |
| GET | `/api/wol/devices` | `wol:read` | Listar Despertar dispositivo |
| POST | `/api/wol/devices` | `wol:write,webterminal:write` | Adicionar Despertar dispositivo |
| POST | `/api/wol/devices/{key}/copy` | `wol:write,webterminal:write` | Duplicar Despertar dispositivo |
| PUT | `/api/wol/devices/{key}` | `wol:write,webterminal:write` | Modificar Despertar dispositivo |
| DELETE | `/api/wol/devices/{key}` | `wol:write` | Excluir Despertar dispositivo |
| PUT | `/api/wol/devices/{key}/enable` | `wol:write` | Ativar ou desativar Despertar dispositivo |
| PUT | `/api/wol/devices-order` | `wol:write` | Reordenar Despertar dispositivo |
| PUT | `/api/wol/devices-enable` | `wol:write` | Ativar ou desativar em lote: Despertar dispositivo |
| POST | `/api/wol/devices-delete` | `wol:write` | Excluir em lote: Despertar dispositivo |
| PUT | `/api/wol/devices-group` | `wol:write` | Definir o grupo de vários itens: Despertar dispositivo |
| GET | `/api/wol/devices/{key}/secrets` | `wol:write` | Ver segredos em texto puro |
| POST | `/api/wol/devices/{key}/wake` | `wol:write` | Enviar o pacote mágico de despertar ao dispositivo |
| POST | `/api/wol/devices/{key}/shutdown` | `wol:write,webterminal:write` | Desligamento remoto (o método por agente também permite reiniciar e suspender) |
| GET | `/api/wol/agents` | `wol:read` | Informações de conexão dos agentes, indexadas pela key do dispositivo |
| POST | `/api/wol/devices/{key}/agent-token` | `wol:write` | Gerar novamente o token do agente; os agentes conectados serão desconectados imediatamente |
| GET | `/api/wol/agent-script/{name}` | `wol:read` | Baixar o script do agente (gately-agent.sh ou gately-agent.ps1) |
| GET | `/api/wol/agent-scripts` | `wol:read` | SHA-256 dos scripts do agente, por nome de arquivo; os comandos de instalação o usam para verificar o script baixado |
| GET | `/api/wol/status` | `wol:read` | Ver o estado online do dispositivo |
| GET | `/api/wol/ssh-targets` | `wol:read,webterminal:read` | Listar conexões SSH utilizáveis para desligamento remoto |
| GET | `/api/wol/bemfa` | `wol:read` | Configurações e status de conexão do Bemfa |
| GET | `/api/wol/bemfa/secrets` | `wol:write` | Ver a chave privada do Bemfa |
| PUT | `/api/wol/bemfa` | `wol:write` | Alterar configurações do Bemfa |
| POST | `/api/wol/public/agent/poll` | Sem login | Long polling de comandos do agente de Wake-on-LAN |
| POST | `/api/wol/public/agent/ack` | Sem login | O agente de Wake-on-LAN confirma um comando ou informa o resultado |
| GET | `/api/wol/public/agent/{name}` | Sem login | Baixar um script do agente de Wake-on-LAN |
| POST | `/api/wol/public/agent/{name}` | Sem login | Baixar um script do agente de Wake-on-LAN |

## Terminal web

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/webterminal/logs` | `webterminal:read` | Ver logs de execução do módulo |
| GET | `/api/webterminal/logs/sources` | `webterminal:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/webterminal/logs/export` | `webterminal:read` | Exportar logs do módulo |
| GET | `/api/webterminal/logs/context` | `webterminal:read` | Ver o contexto de um log de módulo |
| GET | `/api/webterminal/logs/stats` | `webterminal:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/webterminal/logs/debug` | `webterminal:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/webterminal/logs/debug` | `webterminal:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/webterminal/logs/debug` | `webterminal:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/webterminal/logs` | `webterminal:write` | Limpar logs de execução do módulo |
| GET | `/api/webterminal/connections` | `webterminal:read` | Listar Conexão de terminal |
| POST | `/api/webterminal/connections` | `webterminal:write` | Adicionar Conexão de terminal |
| POST | `/api/webterminal/connections/{key}/copy` | `webterminal:write` | Duplicar Conexão de terminal |
| PUT | `/api/webterminal/connections/{key}` | `webterminal:write` | Modificar Conexão de terminal |
| DELETE | `/api/webterminal/connections/{key}` | `webterminal:write` | Excluir Conexão de terminal |
| PUT | `/api/webterminal/connections/{key}/enable` | `webterminal:write` | Ativar ou desativar Conexão de terminal |
| PUT | `/api/webterminal/connections-order` | `webterminal:write` | Reordenar Conexão de terminal |
| PUT | `/api/webterminal/connections-enable` | `webterminal:write` | Ativar ou desativar em lote: Conexão de terminal |
| POST | `/api/webterminal/connections-delete` | `webterminal:write` | Excluir em lote: Conexão de terminal |
| PUT | `/api/webterminal/connections-group` | `webterminal:write` | Definir o grupo de vários itens: Conexão de terminal |
| GET | `/api/webterminal/connections/{key}/secrets` | `webterminal:write` | Ver segredos em texto puro |
| DELETE | `/api/webterminal/connections/{key}/hostkey` | `webterminal:write` | Limpar chaves de host registradas |
| POST | `/api/webterminal/connections/{key}/test` | `webterminal:write` | Testar conexão salva |
| POST | `/api/webterminal/connections/test` | `webterminal:write` | Testar parâmetros de conexão temporários |
| PUT | `/api/webterminal/connections/{key}/quickaccess` | `webterminal:write` | Atalhos de conexão |
| GET | `/api/webterminal/credentials` | `webterminal:read` | Listar Credencial predefinida do terminal |
| POST | `/api/webterminal/credentials` | `webterminal:write` | Adicionar Credencial predefinida do terminal |
| POST | `/api/webterminal/credentials/{key}/copy` | `webterminal:write` | Duplicar Credencial predefinida do terminal |
| PUT | `/api/webterminal/credentials/{key}` | `webterminal:write` | Modificar Credencial predefinida do terminal |
| DELETE | `/api/webterminal/credentials/{key}` | `webterminal:write` | Excluir Credencial predefinida do terminal |
| PUT | `/api/webterminal/credentials/{key}/enable` | `webterminal:write` | Ativar ou desativar Credencial predefinida do terminal |
| PUT | `/api/webterminal/credentials-order` | `webterminal:write` | Reordenar Credencial predefinida do terminal |
| PUT | `/api/webterminal/credentials-enable` | `webterminal:write` | Ativar ou desativar em lote: Credencial predefinida do terminal |
| POST | `/api/webterminal/credentials-delete` | `webterminal:write` | Excluir em lote: Credencial predefinida do terminal |
| GET | `/api/webterminal/credentials/{key}/secrets` | `webterminal:write` | Ver segredos em texto puro |
| GET | `/api/webterminal/connections/{key}/ws` | `webterminal:write` | Abrir sessão de terminal (WebSocket) |
| GET | `/api/webterminal/sessions/{id}/ws` | `webterminal:write` | Anexar a uma sessão de terminal existente (WebSocket) |
| GET | `/api/webterminal/sessions` | `webterminal:read` | Listar sessões de terminal |
| GET | `/api/webterminal/sessions/{id}` | `webterminal:read` | Ver detalhes da sessão de terminal |
| PUT | `/api/webterminal/sessions/{id}/remark` | `webterminal:write` | Modificar a observação da sessão de terminal |
| GET | `/api/webterminal/sessions/{id}/stats` | `webterminal:read` | Ver estatísticas das sessões de terminal |
| DELETE | `/api/webterminal/sessions/{id}` | `webterminal:write` | Fechar sessão de terminal |
| GET | `/api/webterminal/security` | Somente sessão de login | Ver o estado das configurações de segurança do terminal |
| POST | `/api/webterminal/security/agreement` | Somente sessão de login | Confirmar o contrato de uso do terminal |
| POST | `/api/webterminal/security/2fa/setup` | Somente sessão de login | Gerar chave de verificação em duas etapas do terminal |
| POST | `/api/webterminal/security/2fa/enable` | Somente sessão de login | Ativar verificação em duas etapas do terminal |
| POST | `/api/webterminal/security/2fa/disable` | Somente sessão de login | Desativar verificação em duas etapas do terminal |
| POST | `/api/webterminal/security/verify2fa` | Somente sessão de login | Verificar o código de verificação em duas etapas do terminal |
| GET | `/api/webterminal/security/check2fa` | Somente sessão de login | Verificar se a verificação em duas etapas do terminal foi aprovada |
| GET | `/api/webterminal/sftp/{key}/list` | `webterminal:write` | Listar diretório remoto |
| GET | `/api/webterminal/sftp/{key}/read` | `webterminal:write` | Ler arquivo remoto |
| POST | `/api/webterminal/sftp/{key}/write` | `webterminal:write` | Gravar arquivo remoto |
| POST | `/api/webterminal/sftp/{key}/upload` | `webterminal:write` | Enviar arquivo para o host remoto |
| POST | `/api/webterminal/sftp/{key}/mkdir` | `webterminal:write` | Criar diretório remoto |
| POST | `/api/webterminal/sftp/{key}/touch` | `webterminal:write` | Criar arquivo vazio remoto |
| POST | `/api/webterminal/sftp/{key}/rename` | `webterminal:write` | Renomear ou mover arquivo remoto |
| POST | `/api/webterminal/sftp/{key}/copy` | `webterminal:write` | Copiar arquivo remoto |
| POST | `/api/webterminal/sftp/{key}/chmod` | `webterminal:write` | Modificar permissões de arquivo remoto |
| DELETE | `/api/webterminal/sftp/{key}/remove` | `webterminal:write` | Excluir arquivo remoto |
| POST | `/api/webterminal/sftp/{key}/compress` | `webterminal:write` | Compactar arquivos no host remoto |
| POST | `/api/webterminal/sftp/{key}/decompress` | `webterminal:write` | Extrair arquivos no host remoto |
| GET | `/api/webterminal/sftp/{key}/preview-archive` | `webterminal:write` | Pré-visualizar o conteúdo de um pacote compactado remoto |
| GET | `/api/webterminal/settings` | `webterminal:read` | Ler configurações do terminal web |
| PUT | `/api/webterminal/settings` | `webterminal:write` | Salvar configurações do terminal web |
| GET | `/api/webterminal/shells` | `webterminal:read` | Listar shells disponíveis nesta máquina |
| GET | `/api/webterminal/globalshortcuts` | `webterminal:read` | Ler comandos rápidos globais |
| PUT | `/api/webterminal/globalshortcuts` | `webterminal:write` | Salvar comandos rápidos globais |
| GET | `/api/webterminal/splitlayout` | `webterminal:read` | Ler layout de painéis divididos |
| PUT | `/api/webterminal/splitlayout` | `webterminal:write` | Salvar layout de painéis divididos |
| DELETE | `/api/webterminal/splitlayout` | `webterminal:write` | Limpar layout de painéis divididos |

## Tarefa agendada

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/cron/logs` | `cron:read` | Ver logs de execução do módulo |
| GET | `/api/cron/logs/sources` | `cron:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/cron/logs/export` | `cron:read` | Exportar logs do módulo |
| GET | `/api/cron/logs/context` | `cron:read` | Ver o contexto de um log de módulo |
| GET | `/api/cron/logs/stats` | `cron:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/cron/logs/debug` | `cron:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/cron/logs/debug` | `cron:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/cron/logs/debug` | `cron:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/cron/logs` | `cron:write` | Limpar logs de execução do módulo |
| GET | `/api/cron/tasks` | `cron:read` | Listar Tarefa agendada |
| POST | `/api/cron/tasks` | `cron:write` | Adicionar Tarefa agendada |
| POST | `/api/cron/tasks/{key}/copy` | `cron:write` | Duplicar Tarefa agendada |
| PUT | `/api/cron/tasks/{key}` | `cron:write` | Modificar Tarefa agendada |
| DELETE | `/api/cron/tasks/{key}` | `cron:write` | Excluir Tarefa agendada |
| PUT | `/api/cron/tasks/{key}/enable` | `cron:write` | Ativar ou desativar Tarefa agendada |
| PUT | `/api/cron/tasks-order` | `cron:write` | Reordenar Tarefa agendada |
| PUT | `/api/cron/tasks-enable` | `cron:write` | Ativar ou desativar em lote: Tarefa agendada |
| POST | `/api/cron/tasks-delete` | `cron:write` | Excluir em lote: Tarefa agendada |
| PUT | `/api/cron/tasks-group` | `cron:write` | Definir o grupo de vários itens: Tarefa agendada |
| POST | `/api/cron/tasks/{key}/run` | `cron:write` | Executar uma tarefa agendada imediatamente |
| POST | `/api/cron/test` | Somente sessão de login | Executa uma vez como teste uma tarefa (ainda não salva), sem registrar no histórico nem repetir; retorna os valores das variáveis e a requisição e resposta ou a saída do comando |
| POST | `/api/cron/parse` | `cron:write` | Analisar e pré-visualizar expressão Cron |

## Gerenciamento do Docker

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/docker/logs` | `docker:read` | Ver logs de execução do módulo |
| GET | `/api/docker/logs/sources` | `docker:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/docker/logs/export` | `docker:read` | Exportar logs do módulo |
| GET | `/api/docker/logs/context` | `docker:read` | Ver o contexto de um log de módulo |
| GET | `/api/docker/logs/stats` | `docker:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/docker/logs/debug` | `docker:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/docker/logs/debug` | `docker:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/docker/logs/debug` | `docker:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/docker/logs` | `docker:write` | Limpar logs de execução do módulo |
| GET | `/api/docker/tasks` | `docker:read` | Listar tarefas em segundo plano |
| GET | `/api/docker/tasks/{id}` | `docker:read` | Ver progresso e saída das tarefas em segundo plano |
| POST | `/api/docker/tasks/{id}/cancel` | `docker:write` | Cancelar uma tarefa em segundo plano em andamento |
| DELETE | `/api/docker/tasks` | `docker:write` | Limpar tarefas em segundo plano já encerradas |
| GET | `/api/docker/images` | `docker:read` | Listar imagens |
| POST | `/api/docker/images/pull` | `docker:write` | Baixar imagem |
| POST | `/api/docker/images/push` | `docker:write` | Enviar imagem |
| POST | `/api/docker/images/search` | `docker:write` | Pesquisar imagens |
| POST | `/api/docker/images/load` | `docker:write` | Importar arquivo de imagem |
| POST | `/api/docker/images/build` | `docker:write` | Compilar imagem |
| GET | `/api/docker/images/{id}` | `docker:read` | Ver detalhes da imagem |
| POST | `/api/docker/images/{id}/tag` | `docker:write` | Marcar imagem com tag |
| DELETE | `/api/docker/images/{id}` | `docker:write` | Excluir imagem |
| GET | `/api/docker/images/{id}/export` | `docker:write` | Exportar imagem |
| GET | `/api/docker/networks` | `docker:read` | Listar redes |
| POST | `/api/docker/networks` | `docker:write` | Criar rede |
| DELETE | `/api/docker/networks/{id}` | `docker:write` | Excluir rede |
| POST | `/api/docker/networks/{id}/connect` | `docker:write` | Conectar o contêiner à rede |
| POST | `/api/docker/networks/{id}/disconnect` | `docker:write` | Desconectar o contêiner da rede |
| GET | `/api/docker/volumes` | `docker:read` | Listar volumes |
| POST | `/api/docker/volumes` | `docker:write` | Criar volume de dados |
| DELETE | `/api/docker/volumes/{name}` | `docker:write` | Excluir volume de dados |
| GET | `/api/docker/volumes/{name}/export` | `docker:write` | Exportar volume de dados |
| POST | `/api/docker/volumes/{name}/import` | `docker:write` | Importar dados para o volume de dados |
| GET | `/api/docker/compose/projects` | `docker:read` | Listar projetos Compose |
| POST | `/api/docker/compose/projects` | `docker:write` | Criar projeto Compose |
| POST | `/api/docker/compose/{project}/up` | `docker:write` | Iniciar projeto Compose |
| POST | `/api/docker/compose/{project}/pull` | `docker:write` | Baixar imagens do projeto Compose |
| POST | `/api/docker/compose/{project}/{action}` | `docker:write` | Executar operação no projeto Compose |
| GET | `/api/docker/compose/{project}/config` | `docker:write` | Ler arquivo de configuração do Compose |
| PUT | `/api/docker/compose/{project}/config` | `docker:write` | Salvar arquivo de configuração do Compose |
| GET | `/api/docker/compose/{project}/logs` | `docker:read` | Ver logs do projeto Compose |
| DELETE | `/api/docker/compose/{project}` | `docker:write` | Excluir projeto Compose |
| GET | `/api/docker/info` | `docker:read` | Ver informações do mecanismo Docker |
| GET | `/api/docker/disk-usage` | `docker:read` | Ver uso de disco do Docker |
| POST | `/api/docker/prune` | `docker:write` | Limpar recursos Docker não utilizados |
| GET | `/api/docker/settings` | `docker:read` | Ler configurações do módulo Docker |
| PUT | `/api/docker/settings` | `docker:write` | Salvar configurações do módulo Docker |
| GET | `/api/docker/settings/secrets` | `docker:write` | Ver senhas dos registros em texto puro (chaves `registry:<endereço do registro>`) |
| GET | `/api/docker/containers` | `docker:read` | Listar contêineres |
| POST | `/api/docker/containers` | `docker:write` | Criar contêiner |
| POST | `/api/docker/containers/check-all` | `docker:write` | Verificar atualizações de todas as imagens de contêineres |
| POST | `/api/docker/containers/upgrade-batch` | `docker:write` | Atualizar contêineres em lote |
| POST | `/api/docker/images/upgrade-check` | `docker:write` | Verificar se há nova versão da imagem |
| GET | `/api/docker/containers/{id}` | `docker:read` | Ver detalhes do contêiner |
| GET | `/api/docker/containers/{id}/secrets` | `docker:write` | Ver em texto puro as variáveis de ambiente e o comando de inicialização do contêiner |
| DELETE | `/api/docker/containers/{id}` | `docker:write` | Excluir contêiner |
| POST | `/api/docker/containers/{id}/edit` | `docker:write` | Modificar a configuração do contêiner e recriá-lo |
| POST | `/api/docker/containers/{id}/rename` | `docker:write` | Renomear contêiner |
| POST | `/api/docker/containers/{id}/commit` | `docker:write` | Confirmar o contêiner como imagem |
| POST | `/api/docker/containers/{id}/check` | `docker:write` | Verificar se há atualização para a imagem do contêiner |
| POST | `/api/docker/containers/{id}/upgrade` | `docker:write` | Atualizar a imagem do contêiner e recriá-lo |
| POST | `/api/docker/containers/{id}/{action}` | `docker:write` | Executar operação no contêiner |
| GET | `/api/docker/containers/{id}/logs` | `docker:read` | Ver logs do contêiner |
| GET | `/api/docker/containers/{id}/stats` | `docker:read` | Ver uso de recursos do contêiner |
| GET | `/api/docker/containers/{id}/processes` | `docker:read` | Ver processos dentro do contêiner |
| GET | `/api/docker/containers/{id}/files/list` | `docker:write` | Listar diretório dentro do contêiner |
| GET | `/api/docker/containers/{id}/files/read` | `docker:write` | Ler arquivo dentro do contêiner |
| GET | `/api/docker/containers/{id}/files/download` | `docker:write` | Baixar arquivo dentro do contêiner |
| POST | `/api/docker/containers/{id}/files/write` | `docker:write` | Gravar arquivo dentro do contêiner |
| POST | `/api/docker/containers/{id}/files/mkdir` | `docker:write` | Criar diretório dentro do contêiner |
| POST | `/api/docker/containers/{id}/files/rename` | `docker:write` | Renomear arquivo dentro do contêiner |
| POST | `/api/docker/containers/{id}/files/upload` | `docker:write` | Enviar arquivo para o contêiner |
| DELETE | `/api/docker/containers/{id}/files` | `docker:write` | Excluir arquivo dentro do contêiner |
| GET | `/api/docker/containers/{id}/exec` | `docker:write` | Abrir terminal dentro do contêiner (WebSocket) |

## Serviço WebDAV

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/webdav/logs` | `webdav:read` | Ver logs de execução do módulo |
| GET | `/api/webdav/logs/sources` | `webdav:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/webdav/logs/export` | `webdav:read` | Exportar logs do módulo |
| GET | `/api/webdav/logs/context` | `webdav:read` | Ver o contexto de um log de módulo |
| GET | `/api/webdav/logs/stats` | `webdav:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/webdav/logs/debug` | `webdav:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/webdav/logs/debug` | `webdav:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/webdav/logs/debug` | `webdav:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/webdav/logs` | `webdav:write` | Limpar logs de execução do módulo |
| GET | `/api/webdav/settings` | `webdav:read` | Ler configurações do WebDAV |
| GET | `/api/webdav/settings/secrets` | `webdav:write` | Ver senhas dos usuários locais em texto puro |
| GET | `/api/webdav/shared-users` | `webdav:read` | Ler os usuários compartilhados dos serviços de arquivos (endpoint antigo) |
| PUT | `/api/webdav/shared-users` | `webdav:write,ftp:write,smb:write` | Salvar os usuários compartilhados dos serviços de arquivos (endpoint antigo) |
| PUT | `/api/webdav/settings` | `webdav:write` | Salvar configurações do WebDAV |

## Serviço FTP

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/ftp/logs` | `ftp:read` | Ver logs de execução do módulo |
| GET | `/api/ftp/logs/sources` | `ftp:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/ftp/logs/export` | `ftp:read` | Exportar logs do módulo |
| GET | `/api/ftp/logs/context` | `ftp:read` | Ver o contexto de um log de módulo |
| GET | `/api/ftp/logs/stats` | `ftp:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/ftp/logs/debug` | `ftp:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/ftp/logs/debug` | `ftp:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/ftp/logs/debug` | `ftp:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/ftp/logs` | `ftp:write` | Limpar logs de execução do módulo |
| GET | `/api/ftp/settings` | `ftp:read` | Ler configurações do FTP |
| GET | `/api/ftp/settings/secrets` | `ftp:write` | Ver senhas dos usuários locais em texto puro |
| GET | `/api/ftp/shared-users` | `ftp:read` | Ler os usuários compartilhados dos serviços de arquivos (endpoint antigo) |
| PUT | `/api/ftp/shared-users` | `webdav:write,ftp:write,smb:write` | Salvar os usuários compartilhados dos serviços de arquivos (endpoint antigo) |
| PUT | `/api/ftp/settings` | `ftp:write` | Salvar configurações do FTP |

## Serviço SMB

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/smb/logs` | `smb:read` | Ver logs de execução do módulo |
| GET | `/api/smb/logs/sources` | `smb:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/smb/logs/export` | `smb:read` | Exportar logs do módulo |
| GET | `/api/smb/logs/context` | `smb:read` | Ver o contexto de um log de módulo |
| GET | `/api/smb/logs/stats` | `smb:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/smb/logs/debug` | `smb:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/smb/logs/debug` | `smb:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/smb/logs/debug` | `smb:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/smb/logs` | `smb:write` | Limpar logs de execução do módulo |
| GET | `/api/smb/settings` | `smb:read` | Obter configurações do SMB |
| GET | `/api/smb/settings/secrets` | `smb:write` | Ver senhas dos usuários locais em texto puro |
| GET | `/api/smb/shared-users` | `smb:read` | Ler os usuários compartilhados dos serviços de arquivos (endpoint antigo) |
| PUT | `/api/smb/shared-users` | `webdav:write,ftp:write,smb:write` | Salvar os usuários compartilhados dos serviços de arquivos (endpoint antigo) |
| PUT | `/api/smb/settings` | `smb:write` | Salvar configurações do SMB |

## File Browser

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/filebrowser/logs` | `filebrowser:read` | Ver logs de execução do módulo |
| GET | `/api/filebrowser/logs/sources` | `filebrowser:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/filebrowser/logs/export` | `filebrowser:read` | Exportar logs do módulo |
| GET | `/api/filebrowser/logs/context` | `filebrowser:read` | Ver o contexto de um log de módulo |
| GET | `/api/filebrowser/logs/stats` | `filebrowser:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/filebrowser/logs/debug` | `filebrowser:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/filebrowser/logs/debug` | `filebrowser:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/filebrowser/logs/debug` | `filebrowser:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/filebrowser/logs` | `filebrowser:write` | Limpar logs de execução do módulo |
| GET | `/api/filebrowser/instances` | `filebrowser:read` | Listar Instância do File Browser |
| POST | `/api/filebrowser/instances` | `filebrowser:write` | Adicionar Instância do File Browser |
| POST | `/api/filebrowser/instances/{key}/copy` | `filebrowser:write` | Duplicar Instância do File Browser |
| PUT | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Modificar Instância do File Browser |
| DELETE | `/api/filebrowser/instances/{key}` | `filebrowser:write` | Excluir Instância do File Browser |
| PUT | `/api/filebrowser/instances/{key}/enable` | `filebrowser:write` | Ativar ou desativar Instância do File Browser |
| PUT | `/api/filebrowser/instances-order` | `filebrowser:write` | Reordenar Instância do File Browser |
| PUT | `/api/filebrowser/instances-enable` | `filebrowser:write` | Ativar ou desativar em lote: Instância do File Browser |
| POST | `/api/filebrowser/instances-delete` | `filebrowser:write` | Excluir em lote: Instância do File Browser |
| PUT | `/api/filebrowser/instances-group` | `filebrowser:write` | Definir o grupo de vários itens: Instância do File Browser |
| GET | `/api/filebrowser/instances/{key}/secrets` | `filebrowser:write` | Ver segredos em texto puro |
| POST | `/api/filebrowser/instances/{key}/restart` | `filebrowser:write` | Reiniciar uma instância do File Browser |
| GET | `/api/filebrowser/settings` | `filebrowser:read` | Ler as configurações do programa File Browser |
| PUT | `/api/filebrowser/settings` | `filebrowser:write` | Salvar as configurações do programa File Browser |
| GET | `/api/filebrowser/install` | `filebrowser:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/filebrowser/install` | `filebrowser:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/filebrowser/install/check` | `filebrowser:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/filebrowser/install/rollback` | `filebrowser:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/filebrowser/install` | `filebrowser:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/filebrowser/install/backups/{id}` | `filebrowser:write` | Excluir uma versão anterior salva |
| POST | `/api/filebrowser/reset` | `filebrowser:write` | Restaurar as configurações padrão do módulo |

## Montagens de armazenamento

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/storage/logs` | `storage:read` | Ver logs de execução do módulo |
| GET | `/api/storage/logs/sources` | `storage:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/storage/logs/export` | `storage:read` | Exportar logs do módulo |
| GET | `/api/storage/logs/context` | `storage:read` | Ver o contexto de um log de módulo |
| GET | `/api/storage/logs/stats` | `storage:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/storage/logs/debug` | `storage:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/storage/logs/debug` | `storage:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/storage/logs/debug` | `storage:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/storage/logs` | `storage:write` | Limpar logs de execução do módulo |
| GET | `/api/storage/mounts` | `storage:read` | Listar Montagens de armazenamento |
| POST | `/api/storage/mounts` | `storage:write` | Adicionar Montagens de armazenamento |
| POST | `/api/storage/mounts/{key}/copy` | `storage:write` | Duplicar Montagens de armazenamento |
| PUT | `/api/storage/mounts/{key}` | `storage:write` | Modificar Montagens de armazenamento |
| DELETE | `/api/storage/mounts/{key}` | `storage:write` | Excluir Montagens de armazenamento |
| PUT | `/api/storage/mounts/{key}/enable` | `storage:write` | Ativar ou desativar Montagens de armazenamento |
| PUT | `/api/storage/mounts-order` | `storage:write` | Reordenar Montagens de armazenamento |
| PUT | `/api/storage/mounts-enable` | `storage:write` | Ativar ou desativar em lote: Montagens de armazenamento |
| POST | `/api/storage/mounts-delete` | `storage:write` | Excluir em lote: Montagens de armazenamento |
| PUT | `/api/storage/mounts-group` | `storage:write` | Definir o grupo de vários itens: Montagens de armazenamento |
| GET | `/api/storage/mounts/{key}/secrets` | `storage:write` | Ver segredos em texto puro |
| GET | `/api/storage/files/{key}/list` | `storage:write` | Listar diretório de armazenamento |
| GET | `/api/storage/files/{key}/download` | `storage:write` | Baixar arquivo do armazenamento |
| POST | `/api/storage/files/{key}/upload` | `storage:write` | Enviar arquivo para o armazenamento |
| POST | `/api/storage/files/{key}/mkdir` | `storage:write` | Criar diretório de armazenamento |
| POST | `/api/storage/files/{key}/rename` | `storage:write` | Renomear ou mover arquivo do armazenamento |
| DELETE | `/api/storage/files/{key}` | `storage:write` | Excluir arquivo do armazenamento |

## Montagem rclone

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/rclone/logs` | `rclone:read` | Ver logs de execução do módulo |
| GET | `/api/rclone/logs/sources` | `rclone:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/rclone/logs/export` | `rclone:read` | Exportar logs do módulo |
| GET | `/api/rclone/logs/context` | `rclone:read` | Ver o contexto de um log de módulo |
| GET | `/api/rclone/logs/stats` | `rclone:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/rclone/logs/debug` | `rclone:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/rclone/logs/debug` | `rclone:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/rclone/logs/debug` | `rclone:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/rclone/logs` | `rclone:write` | Limpar logs de execução do módulo |
| GET | `/api/rclone/mounts` | `rclone:read` | Listar Entrada |
| POST | `/api/rclone/mounts` | `rclone:write` | Adicionar Entrada |
| POST | `/api/rclone/mounts/{key}/copy` | `rclone:write` | Duplicar Entrada |
| PUT | `/api/rclone/mounts/{key}` | `rclone:write` | Modificar Entrada |
| DELETE | `/api/rclone/mounts/{key}` | `rclone:write` | Excluir Entrada |
| PUT | `/api/rclone/mounts/{key}/enable` | `rclone:write` | Ativar ou desativar Entrada |
| PUT | `/api/rclone/mounts-order` | `rclone:write` | Reordenar Entrada |
| PUT | `/api/rclone/mounts-enable` | `rclone:write` | Ativar ou desativar em lote: Entrada |
| POST | `/api/rclone/mounts-delete` | `rclone:write` | Excluir em lote: Entrada |
| PUT | `/api/rclone/mounts-group` | `rclone:write` | Definir o grupo de vários itens: Entrada |
| GET | `/api/rclone/mounts/{key}/secrets` | `rclone:write` | Ver segredos em texto puro |
| POST | `/api/rclone/mounts/{key}/restart` | `rclone:write` | Reiniciar um ponto de montagem do rclone |
| GET | `/api/rclone/settings` | `rclone:read` | Ler configurações do programa rclone |
| PUT | `/api/rclone/settings` | `rclone:write` | Salvar configurações do programa rclone |
| GET | `/api/rclone/install` | `rclone:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/rclone/install` | `rclone:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/rclone/install/check` | `rclone:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/rclone/install/rollback` | `rclone:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/rclone/install` | `rclone:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/rclone/install/backups/{id}` | `rclone:write` | Excluir uma versão anterior salva |
| POST | `/api/rclone/reset` | `rclone:write` | Restaurar as configurações padrão do módulo |

## Central de notificações

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/notify/logs` | `notify:read` | Ver logs de execução do módulo |
| GET | `/api/notify/logs/sources` | `notify:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/notify/logs/export` | `notify:read` | Exportar logs do módulo |
| GET | `/api/notify/logs/context` | `notify:read` | Ver o contexto de um log de módulo |
| GET | `/api/notify/logs/stats` | `notify:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/notify/logs/debug` | `notify:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/notify/logs/debug` | `notify:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/notify/logs/debug` | `notify:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/notify/logs` | `notify:write` | Limpar logs de execução do módulo |
| GET | `/api/notify/channels` | `notify:read` | Listar Canais de notificação |
| POST | `/api/notify/channels` | `notify:write` | Adicionar Canais de notificação |
| POST | `/api/notify/channels/{key}/copy` | `notify:write` | Duplicar Canais de notificação |
| PUT | `/api/notify/channels/{key}` | `notify:write` | Modificar Canais de notificação |
| DELETE | `/api/notify/channels/{key}` | `notify:write` | Excluir Canais de notificação |
| PUT | `/api/notify/channels/{key}/enable` | `notify:write` | Ativar ou desativar Canais de notificação |
| PUT | `/api/notify/channels-order` | `notify:write` | Reordenar Canais de notificação |
| PUT | `/api/notify/channels-enable` | `notify:write` | Ativar ou desativar em lote: Canais de notificação |
| POST | `/api/notify/channels-delete` | `notify:write` | Excluir em lote: Canais de notificação |
| PUT | `/api/notify/channels-group` | `notify:write` | Definir o grupo de vários itens: Canais de notificação |
| GET | `/api/notify/channels/{key}/secrets` | `notify:write` | Ver segredos em texto puro |
| GET | `/api/notify/rules` | `notify:read` | Listar Regras de notificação |
| POST | `/api/notify/rules` | `notify:write` | Adicionar Regras de notificação |
| POST | `/api/notify/rules/{key}/copy` | `notify:write` | Duplicar Regras de notificação |
| PUT | `/api/notify/rules/{key}` | `notify:write` | Modificar Regras de notificação |
| DELETE | `/api/notify/rules/{key}` | `notify:write` | Excluir Regras de notificação |
| PUT | `/api/notify/rules/{key}/enable` | `notify:write` | Ativar ou desativar Regras de notificação |
| PUT | `/api/notify/rules-order` | `notify:write` | Reordenar Regras de notificação |
| PUT | `/api/notify/rules-enable` | `notify:write` | Ativar ou desativar em lote: Regras de notificação |
| POST | `/api/notify/rules-delete` | `notify:write` | Excluir em lote: Regras de notificação |
| PUT | `/api/notify/rules-group` | `notify:write` | Definir o grupo de vários itens: Regras de notificação |
| GET | `/api/notify/settings` | `notify:read` | Ler as configurações de notificação |
| PUT | `/api/notify/settings` | `notify:write` | Salvar as configurações de notificação |
| GET | `/api/notify/event-types` | `notify:read` | Tipos de evento que podem ser assinados |
| GET | `/api/notify/history` | `notify:read` | Registros de entrega recentes |
| POST | `/api/notify/channels/{key}/test` | Somente sessão de login | Enviar notificação de teste ao canal |
| POST | `/api/notify/channels/test-webhook` | Somente sessão de login | Envia uma notificação de teste com a configuração (ainda não salva) de um canal webhook; retorna os valores das variáveis, a requisição gerada e a resposta |
| GET | `/api/notify/pending` | `notify:read` | Notificações pendentes |
| DELETE | `/api/notify/pending` | `notify:write` | Limpar notificações pendentes |

## ntfy

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/ntfy/logs` | `ntfy:read` | Ver logs de execução do módulo |
| GET | `/api/ntfy/logs/sources` | `ntfy:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/ntfy/logs/export` | `ntfy:read` | Exportar logs do módulo |
| GET | `/api/ntfy/logs/context` | `ntfy:read` | Ver o contexto de um log de módulo |
| GET | `/api/ntfy/logs/stats` | `ntfy:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/ntfy/logs/debug` | `ntfy:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/ntfy/logs/debug` | `ntfy:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/ntfy/logs/debug` | `ntfy:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/ntfy/logs` | `ntfy:write` | Limpar logs de execução do módulo |
| GET | `/api/ntfy/server` | `ntfy:read` | Ler a configuração e o estado do servidor ntfy |
| PUT | `/api/ntfy/server` | `ntfy:write` | Salvar a configuração do servidor ntfy e iniciá-lo ou pará-lo conforme necessário |
| GET | `/api/ntfy/server/secrets` | `ntfy:write` | Exibir a senha do administrador e o token de acesso em texto claro |
| POST | `/api/ntfy/restart` | `ntfy:write` | Reiniciar o servidor ntfy |
| GET | `/api/ntfy/settings` | `ntfy:read` | Ler as configurações do programa ntfy |
| PUT | `/api/ntfy/settings` | `ntfy:write` | Salvar as configurações do programa ntfy |
| GET | `/api/ntfy/install` | `ntfy:read` | Ver as informações de instalação e o progresso de um programa gerenciado |
| POST | `/api/ntfy/install` | `ntfy:write` | Instalar ou atualizar online um programa gerenciado |
| POST | `/api/ntfy/install/check` | `ntfy:write` | Verificar atualizações de um programa gerenciado |
| POST | `/api/ntfy/install/rollback` | `ntfy:write` | Mudar para uma versão anterior salva |
| DELETE | `/api/ntfy/install` | `ntfy:write` | Desinstalar um programa gerenciado |
| DELETE | `/api/ntfy/install/backups/{id}` | `ntfy:write` | Excluir uma versão anterior salva |
| POST | `/api/ntfy/reset` | `ntfy:write` | Restaurar as configurações padrão do módulo |

## Desempenho

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/perf/logs` | `perf:read` | Ver logs de execução do módulo |
| GET | `/api/perf/logs/sources` | `perf:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/perf/logs/export` | `perf:read` | Exportar logs do módulo |
| GET | `/api/perf/logs/context` | `perf:read` | Ver o contexto de um log de módulo |
| GET | `/api/perf/logs/stats` | `perf:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/perf/logs/debug` | `perf:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/perf/logs/debug` | `perf:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/perf/logs/debug` | `perf:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/perf/logs` | `perf:write` | Limpar logs de execução do módulo |
| GET | `/api/perf/rules` | `perf:read` | Listar Regras de alerta de desempenho |
| POST | `/api/perf/rules` | `perf:write` | Adicionar Regras de alerta de desempenho |
| POST | `/api/perf/rules/{key}/copy` | `perf:write` | Duplicar Regras de alerta de desempenho |
| PUT | `/api/perf/rules/{key}` | `perf:write` | Modificar Regras de alerta de desempenho |
| DELETE | `/api/perf/rules/{key}` | `perf:write` | Excluir Regras de alerta de desempenho |
| PUT | `/api/perf/rules/{key}/enable` | `perf:write` | Ativar ou desativar Regras de alerta de desempenho |
| PUT | `/api/perf/rules-order` | `perf:write` | Reordenar Regras de alerta de desempenho |
| PUT | `/api/perf/rules-enable` | `perf:write` | Ativar ou desativar em lote: Regras de alerta de desempenho |
| POST | `/api/perf/rules-delete` | `perf:write` | Excluir em lote: Regras de alerta de desempenho |
| PUT | `/api/perf/rules-group` | `perf:write` | Definir o grupo de vários itens: Regras de alerta de desempenho |
| GET | `/api/perf/metrics` | `perf:read` | Métricas disponíveis para alertas |
| GET | `/api/perf/overview` | `perf:read` | Histórico do host e do processo (?range=60s|1h|24h) |
| GET | `/api/perf/sites` | `perf:read` | Métricas de cada site em aproximadamente os últimos 60 segundos |
| GET | `/api/perf/alerts` | `perf:read` | Alertas em andamento (pendentes e disparados) |
| GET | `/api/perf/processes` | `perf:read` | Processos gerenciados (frpc, tailscaled etc.) com o uso de recursos atual e dos últimos 60 segundos aproximadamente |

## Monitoramento de disponibilidade

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/uptime/logs` | `uptime:read` | Ver logs de execução do módulo |
| GET | `/api/uptime/logs/sources` | `uptime:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/uptime/logs/export` | `uptime:read` | Exportar logs do módulo |
| GET | `/api/uptime/logs/context` | `uptime:read` | Ver o contexto de um log de módulo |
| GET | `/api/uptime/logs/stats` | `uptime:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/uptime/logs/debug` | `uptime:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/uptime/logs/debug` | `uptime:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/uptime/logs/debug` | `uptime:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/uptime/logs` | `uptime:write` | Limpar logs de execução do módulo |
| GET | `/api/uptime/monitors` | `uptime:read` | Listar Destinos do monitoramento de disponibilidade |
| POST | `/api/uptime/monitors` | Somente sessão de login | Adicionar Destinos do monitoramento de disponibilidade |
| POST | `/api/uptime/monitors/{key}/copy` | Somente sessão de login | Duplicar Destinos do monitoramento de disponibilidade |
| PUT | `/api/uptime/monitors/{key}` | `uptime:write` | Modificar Destinos do monitoramento de disponibilidade |
| DELETE | `/api/uptime/monitors/{key}` | `uptime:write` | Excluir Destinos do monitoramento de disponibilidade |
| PUT | `/api/uptime/monitors/{key}/enable` | `uptime:write` | Ativar ou desativar Destinos do monitoramento de disponibilidade |
| PUT | `/api/uptime/monitors-order` | `uptime:write` | Reordenar Destinos do monitoramento de disponibilidade |
| PUT | `/api/uptime/monitors-enable` | `uptime:write` | Ativar ou desativar em lote: Destinos do monitoramento de disponibilidade |
| POST | `/api/uptime/monitors-delete` | `uptime:write` | Excluir em lote: Destinos do monitoramento de disponibilidade |
| PUT | `/api/uptime/monitors-group` | `uptime:write` | Definir o grupo de vários itens: Destinos do monitoramento de disponibilidade |
| GET | `/api/uptime/windows` | `uptime:read` | Listar Janela de manutenção |
| POST | `/api/uptime/windows` | `uptime:write` | Adicionar Janela de manutenção |
| POST | `/api/uptime/windows/{key}/copy` | `uptime:write` | Duplicar Janela de manutenção |
| PUT | `/api/uptime/windows/{key}` | `uptime:write` | Modificar Janela de manutenção |
| DELETE | `/api/uptime/windows/{key}` | `uptime:write` | Excluir Janela de manutenção |
| PUT | `/api/uptime/windows/{key}/enable` | `uptime:write` | Ativar ou desativar Janela de manutenção |
| PUT | `/api/uptime/windows-order` | `uptime:write` | Reordenar Janela de manutenção |
| PUT | `/api/uptime/windows-enable` | `uptime:write` | Ativar ou desativar em lote: Janela de manutenção |
| POST | `/api/uptime/windows-delete` | `uptime:write` | Excluir em lote: Janela de manutenção |
| GET | `/api/uptime/settings` | `uptime:read` | Ler as configurações do monitoramento de disponibilidade |
| PUT | `/api/uptime/settings` | `uptime:write` | Salvar as configurações do monitoramento de disponibilidade |
| GET | `/api/uptime/status` | `uptime:read` | Estado geral do monitoramento de disponibilidade |
| GET | `/api/uptime/monitors/{key}/samples` | `uptime:read` | Registros de amostras do monitoramento |
| POST | `/api/uptime/monitors/{key}/check` | `uptime:write` | Verificar agora |
| GET | `/api/uptime/incidents` | `uptime:read` | Registros recentes de quedas e recuperações |
| POST | `/api/uptime/test` | `uptime:write` | Testar uma vez com a configuração não salva |

## Diagnóstico de rede

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/nettools/logs` | `nettools:read` | Ver logs de execução do módulo |
| GET | `/api/nettools/logs/sources` | `nettools:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/nettools/logs/export` | `nettools:read` | Exportar logs do módulo |
| GET | `/api/nettools/logs/context` | `nettools:read` | Ver o contexto de um log de módulo |
| GET | `/api/nettools/logs/stats` | `nettools:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/nettools/logs/debug` | `nettools:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/nettools/logs/debug` | `nettools:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/nettools/logs/debug` | `nettools:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/nettools/logs` | `nettools:write` | Limpar logs de execução do módulo |
| POST | `/api/nettools/run` | `nettools:write` | Executar ferramenta de diagnóstico e retornar a tarefa (tool: ping / traceroute / tcp / dns / speed / scan) |
| GET | `/api/nettools/tasks` | `nettools:read` | Tarefas de diagnóstico recentes |
| GET | `/api/nettools/tasks/{id}` | `nettools:read` | Detalhes e saída da tarefa |
| DELETE | `/api/nettools/tasks/{id}` | `nettools:write` | Cancelar a tarefa em execução ou excluir uma tarefa já encerrada |
| GET | `/api/nettools/settings` | `nettools:read` | Configurações de diagnóstico |
| PUT | `/api/nettools/settings` | `nettools:write` | Modificar a lista de sondagem proibida |
| GET | `/api/nettools/networks` | `nettools:read` | Faixas de rede desta máquina disponíveis para varredura da rede local |

## Backup de configuração

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/backup/logs` | `backup:read` | Ver logs de execução do módulo |
| GET | `/api/backup/logs/sources` | `backup:read` | Listar todas as origens dos logs do módulo |
| GET | `/api/backup/logs/export` | `backup:read` | Exportar logs do módulo |
| GET | `/api/backup/logs/context` | `backup:read` | Ver o contexto de um log de módulo |
| GET | `/api/backup/logs/stats` | `backup:read` | Visão geral de anomalias nos logs do módulo |
| GET | `/api/backup/logs/debug` | `backup:read` | Ver o estado da depuração temporária dos logs do módulo |
| POST | `/api/backup/logs/debug` | `backup:write` | Ativar temporariamente o nível de depuração dos logs do módulo |
| DELETE | `/api/backup/logs/debug` | `backup:write` | Encerrar a depuração temporária dos logs do módulo |
| DELETE | `/api/backup/logs` | `backup:write` | Limpar logs de execução do módulo |
| GET | `/api/backup/targets` | `backup:read` | Listar Destino do backup |
| POST | `/api/backup/targets` | `backup:write` | Adicionar Destino do backup |
| POST | `/api/backup/targets/{key}/copy` | `backup:write` | Duplicar Destino do backup |
| PUT | `/api/backup/targets/{key}` | `backup:write` | Modificar Destino do backup |
| DELETE | `/api/backup/targets/{key}` | `backup:write` | Excluir Destino do backup |
| PUT | `/api/backup/targets/{key}/enable` | `backup:write` | Ativar ou desativar Destino do backup |
| PUT | `/api/backup/targets-order` | `backup:write` | Reordenar Destino do backup |
| PUT | `/api/backup/targets-enable` | `backup:write` | Ativar ou desativar em lote: Destino do backup |
| POST | `/api/backup/targets-delete` | `backup:write` | Excluir em lote: Destino do backup |
| GET | `/api/backup/settings` | `backup:read` | Configurações de backup |
| PUT | `/api/backup/settings` | `backup:write` | Modificar configurações de backup (enviar o marcador no lugar da senha mantém o valor atual) |
| GET | `/api/backup/secrets` | Somente sessão de login | Ver segredos em texto puro |
| POST | `/api/backup/run` | `backup:write` | Fazer um backup agora |
| GET | `/api/backup/status` | `backup:read` | Resultado do último backup e horário da próxima execução |
| GET | `/api/backup/mounts` | `backup:read` | Pontos de montagem de armazenamento que podem ser destino de backup |
| GET | `/api/backup/mail-channels` | `backup:read` | Canais de e-mail usáveis como destino de backup (da central de notificações) |
| GET | `/api/backup/local` | Somente sessão de login | Lista de arquivos de backup locais |
| GET | `/api/backup/local/{name}` | Somente sessão de login | Baixar arquivo de backup local |

## Credenciais de provedores DNS

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/dnscreds/credentials` | `dnscreds:read` | Listar credenciais de provedores DNS |
| POST | `/api/dnscreds/credentials` | `dnscreds:write` | Adicionar Credenciais de provedores DNS |
| POST | `/api/dnscreds/credentials/{key}/copy` | `dnscreds:write` | Duplicar Credenciais de provedores DNS |
| PUT | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Alterar uma credencial de provedor DNS |
| DELETE | `/api/dnscreds/credentials/{key}` | `dnscreds:write` | Excluir uma credencial de provedor DNS |
| PUT | `/api/dnscreds/credentials/{key}/enable` | `dnscreds:write` | Ativar ou desativar Credenciais de provedores DNS |
| PUT | `/api/dnscreds/credentials-order` | `dnscreds:write` | Reordenar Credenciais de provedores DNS |
| PUT | `/api/dnscreds/credentials-enable` | `dnscreds:write` | Ativar ou desativar em lote: Credenciais de provedores DNS |
| POST | `/api/dnscreds/credentials-delete` | `dnscreds:write` | Excluir em lote: Credenciais de provedores DNS |
| GET | `/api/dnscreds/credentials/{key}/secrets` | `dnscreds:write` | Ver segredos em texto puro |
| GET | `/api/dnscreds/providers` | `dnscreds:read` | Listar provedores DNS |

## Usuários compartilhados dos serviços de arquivos

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/fileusers` | `fileusers:read` | Ler os usuários compartilhados dos serviços de arquivos |
| PUT | `/api/fileusers` | `fileusers:write` | Salvar os usuários compartilhados dos serviços de arquivos |
| GET | `/api/fileusers/secrets` | `fileusers:write` | Ver senhas dos usuários compartilhados em texto puro |

## Sistema

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/health` | Sem login | Verificação de saúde |
| GET | `/api/session` | Qualquer token válido | Ver a identidade autenticada atual |
| GET | `/api/status` | `status:read` | Ver o estado do sistema e dos módulos |
| PUT | `/api/system/server-name` | Somente sessão de login | Definir o nome do servidor |
| GET | `/api/system/security` | `system:read` | Consultar a pontuação de segurança do painel de administração |
| PUT | `/api/system/security/ack` | Somente sessão de login | Ignorar ou restaurar lembretes de reforço |
| GET | `/api/logs` | `logs:read` | Ver logs do sistema |
| GET | `/api/logs/sources` | `logs:read` | Listar todas as origens dos logs do sistema |
| GET | `/api/logs/export` | `logs:read` | Exportar logs do sistema |
| GET | `/api/logs/context` | `logs:read` | Ver o contexto de um log do sistema |
| GET | `/api/logs/multi` | `logs:read` | Consultar logs de execução entre módulos |
| GET | `/api/logs/multi/export` | `logs:read` | Exportar logs de execução entre módulos |
| GET | `/api/logs/stats` | `logs:read` | Visão geral de anomalias nos logs do sistema |
| GET | `/api/logs/storage` | `logs:read` | Ver o estado de armazenamento dos logs de execução |
| GET | `/api/logs/debug` | `logs:read` | Ver o estado da depuração temporária dos logs do sistema |
| POST | `/api/logs/debug` | `logs:write` | Ativar temporariamente o nível de depuração dos logs do sistema |
| DELETE | `/api/logs/debug` | `logs:write` | Encerrar a depuração temporária dos logs do sistema |
| POST | `/api/logs/redact` | `logs:read` | Ocultar dados sensíveis de trechos de log |
| GET | `/api/logs/timeline` | `logs:read` | Consultar a linha do tempo de incidentes |
| GET | `/api/logs/timeline/objects` | `logs:read` | Listar os objetos selecionáveis na linha do tempo de incidentes |
| GET | `/api/instances` | `instances:read` | Ler os favoritos de instâncias |
| PUT | `/api/instances` | `instances:write` | Salvar os favoritos de instâncias |
| GET | `/api/instances/status` | `instances:read` | Resumir o estado das instâncias vinculadas |
| PUT | `/api/instances/{key}/binding` | Somente sessão de login | Vincular uma instância com um token somente leitura |
| DELETE | `/api/instances/{key}/binding` | Somente sessão de login | Desvincular uma instância |
| GET | `/api/system/settings` | Somente sessão de login | Ler configurações globais |
| PUT | `/api/system/settings` | Somente sessão de login | Salvar configurações globais |
| GET | `/api/system/settings/secrets` | Somente sessão de login | Ver Client Secrets do login de terceiros em texto puro |
| POST | `/api/system/settings/syslog-test` | Somente sessão de login | Enviar um log de teste syslog |
| GET | `/api/system/info` | `status:read` | Ver informações do sistema |
| GET | `/api/system/storage` | `system:read` | Ver uso de armazenamento |
| GET | `/api/system/nettraffic` | `status:read` | Consultar estatísticas de tráfego das interfaces |
| DELETE | `/api/system/nettraffic` | Somente sessão de login | Limpar estatísticas de tráfego das interfaces |
| GET | `/api/system/update` | `status:read` | Verificar novas versões e avisos de segurança |
| GET | `/api/system/update/state` | `status:read` | Ver o resultado da última verificação de atualizações |
| POST | `/api/system/upgrade` | Somente sessão de login | Atualizar online para a versão mais recente |
| GET | `/api/system/upgrade/status` | Somente sessão de login | Ver o progresso da atualização online |
| POST | `/api/system/upgrade/cancel` | Somente sessão de login | Cancelar a atualização online |
| POST | `/api/system/upgrade/upload` | Somente sessão de login | Atualizar com um pacote enviado |
| GET | `/api/system/backup` | Somente sessão de login | Baixar backup da configuração |
| GET | `/api/system/diagnostics` | Somente sessão de login | Exportar pacote de diagnóstico anonimizado |
| GET | `/api/audit` | Somente sessão de login | Consultar o log de auditoria |
| GET | `/api/metrics` | `metrics:read` | Métricas globais do Prometheus |
| GET | `/api/history` | Somente sessão de login | Listar versões do histórico de configuração |
| GET | `/api/history/{name}/{id}/diff` | Somente sessão de login | Comparar uma versão do histórico com a configuração atual |
| GET | `/api/history/{name}/{id}/changes` | Somente sessão de login | Mudanças em nível de objeto ao reverter para uma versão histórica |
| POST | `/api/history/{name}/{id}/restore` | Somente sessão de login | Reverter uma configuração para uma versão do histórico |
| POST | `/api/system/restore` | Somente sessão de login | Restaurar a configuração a partir do backup |
| POST | `/api/system/restore/check` | Somente sessão de login | Pré-verificação da restauração |
| POST | `/api/system/restart` | Somente sessão de login | Reiniciar o Gately |
| GET | `/api/system/confirm` | Somente sessão de login | Ver a alteração de configuração pendente |
| GET | `/api/system/confirm/connect` | Somente sessão de login | Confirmar a alteração de configuração |
| POST | `/api/system/confirm/rollback` | Somente sessão de login | Reverter agora a alteração de configuração pendente |
| POST | `/api/system/changeset/begin` | Somente sessão de login | Iniciar alterações em lote |
| POST | `/api/system/changeset/check` | Somente sessão de login | Verificar se as alterações em lote podem ser aplicadas |
| POST | `/api/system/changeset/apply` | Somente sessão de login | Aplicar alterações em lote |
| POST | `/api/system/changeset/discard` | Somente sessão de login | Descartar alterações em lote |
| GET | `/api/system/access-path` | Somente sessão de login | Ver o caminho de acesso atual |
| GET | `/api/system/refs/{kind}/{key}` | Somente sessão de login | Ver as referências e o impacto de mudança de um objeto |
| POST | `/api/system/access-path/check` | Somente sessão de login | Verificar se uma alteração afeta o caminho de acesso atual |
| POST | `/api/system/selfcheck` | Somente sessão de login | Autoverificação de rede e configuração |
| PUT | `/api/system/selfcheck/ignore` | Somente sessão de login | Ignorar ou restaurar um item do autodiagnóstico |
| GET | `/api/system/public-ip` | `status:read` | Ver endereços IP públicos |
| POST | `/api/system/public-ip` | Somente sessão de login | Consultar endereços IP públicos |
| GET | `/api/system/onboarding` | Somente sessão de login | Estado da introdução do primeiro início |
| POST | `/api/system/onboarding/dismiss` | Somente sessão de login | Concluir ou fechar a introdução do primeiro início |
| POST | `/api/system/onboarding/scenes` | Somente sessão de login | Registrar os cenários de uso escolhidos |
| POST | `/api/system/onboarding/done` | Somente sessão de login | Marcar um item de Primeiros passos como concluído |
| POST | `/api/system/probe` | Somente sessão de login | Testar se um endereço de backend está acessível |
| GET | `/api/geoip/lookup` | Qualquer token válido | Consultar a localização de endereços IP |
| GET | `/api/openapi.json` | Qualquer token válido | Obter a descrição OpenAPI desta API |

## Importação de configuração

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| POST | `/api/import/lucky` | `import:write` | Importar configuração do Lucky |

## Token de API

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| GET | `/api/tokens` | Somente sessão de login | Listar tokens de API |
| GET | `/api/tokens/scopes` | Somente sessão de login | Listar domínios de permissão autorizáveis |
| POST | `/api/tokens` | Somente sessão de login | Criar token de API |
| PUT | `/api/tokens/order` | Somente sessão de login | Reordenar tokens de API |
| PUT | `/api/tokens/group` | Somente sessão de login | Definir o grupo de vários tokens de API |
| PUT | `/api/tokens/{id}` | Somente sessão de login | Alterar nome, grupo, permissões, expiração e estado de um token de API |
| POST | `/api/tokens/{id}/regenerate` | Somente sessão de login | Regenerar o texto simples do token |
| DELETE | `/api/tokens/{id}` | Somente sessão de login | Excluir token de API |

## Conta

| Método | Caminho | Permissão necessária | Descrição |
| --- | --- | --- | --- |
| PUT | `/api/account` | Somente sessão de login | Modificar usuário e senha do administrador |
| POST | `/api/account/sessions/revoke` | Somente sessão de login | Sair de todos os dispositivos |
| PUT | `/api/account/ui-language` | Somente sessão de login | Registrar o idioma do console de administração |
| GET | `/api/account/ui-theme` | Somente sessão de login | Ler as preferências de tema da interface de administração |
| PUT | `/api/account/ui-theme` | Somente sessão de login | Salvar as preferências de tema da interface de administração |
| POST | `/api/account/password-check` | Somente sessão de login | Verificar previamente a força da senha |
| GET | `/api/account/password-login` | Somente sessão de login | Consultar se o login por senha está desativado |
| PUT | `/api/account/password-login` | Somente sessão de login | Desativar ou ativar o login por senha do administrador |
| GET | `/api/account/passkeys` | Somente sessão de login | Listar Passkeys registradas |
| POST | `/api/account/passkeys/begin` | Somente sessão de login | Iniciar o registro de uma Passkey |
| POST | `/api/account/passkeys` | Somente sessão de login | Concluir o registro da Passkey |
| DELETE | `/api/account/passkeys/{id}` | Somente sessão de login | Excluir uma Passkey |
| GET | `/api/account/users` | Somente sessão de login | Listar contas somente leitura |
| POST | `/api/account/users` | Somente sessão de login | Criar uma conta somente leitura |
| PUT | `/api/account/users/{name}` | Somente sessão de login | Redefinir a senha de uma conta somente leitura |
| DELETE | `/api/account/users/{name}` | Somente sessão de login | Excluir uma conta somente leitura |
| GET | `/api/account/totp` | Somente sessão de login | Ver o estado da verificação em duas etapas |
| POST | `/api/account/totp/setup` | Somente sessão de login | Gerar chave de verificação em duas etapas |
| POST | `/api/account/totp/enable` | Somente sessão de login | Ativar verificação em duas etapas |
| POST | `/api/account/totp/disable` | Somente sessão de login | Desativar verificação em duas etapas |

## Estruturas de dados

### app.healthResp

| Campo | Tipo |
| --- | --- |
| `status` | string |

### backup.LocalFile

| Campo | Tipo |
| --- | --- |
| `modTime` | Hora (RFC 3339) |
| `name` | string |
| `size` | integer |

### backup.Result

| Campo | Tipo |
| --- | --- |
| `error` | string |
| `file` | string |
| `ok` | boolean |
| `pruned` | integer |
| `target` | string |

### backup.Settings

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### backup.Status

| Campo | Tipo |
| --- | --- |
| `lastRun` | Hora (RFC 3339) |
| `manual` | boolean |
| `nextRun` | Hora (RFC 3339) |
| `results` | Array de `backup.Result` |
| `running` | boolean |

### backup.Target

| Campo | Tipo |
| --- | --- |
| `channel` | string |
| `dir` | string |
| `enable` | boolean |
| `key` | string |
| `kind` | string |
| `mount` | string |
| `name` | string |

### backup.settingsView

| Campo | Tipo |
| --- | --- |
| `effectiveName` | string |
| `enable` | boolean |
| `hasPassword` | boolean |
| `keep` | integer |
| `localEnable` | boolean |
| `password` | string |
| `schedule` | string |

### banlist.Entry

| Campo | Tipo |
| --- | --- |
| `count` | integer |
| `created` | Hora (RFC 3339) |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Hora (RFC 3339) |

### cloudflared.Tunnel

| Campo | Tipo |
| --- | --- |
| `apiToken` | string |
| `edgeIpVersion` | string |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mode` | string |
| `name` | string |
| `protocol` | string |
| `remark` | string |
| `service` | string |
| `token` | string |

### cron.Task

| Campo | Tipo |
| --- | --- |
| `command` | string |
| `enable` | boolean |
| `group` | string |
| `http` | `webhook.Config` |
| `key` | string |
| `logOutput` | string |
| `muteFail` | boolean |
| `name` | string |
| `remark` | string |
| `retries` | integer |
| `retryInterval` | integer |
| `spec` | string |
| `type` | string |

### crud.batchDeleteRequest

| Campo | Tipo |
| --- | --- |
| `keys` | Array de string |

### crud.batchEnableRequest

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `keys` | Array de string |

### crud.enableRequest

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |

### crud.groupRequest

| Campo | Tipo |
| --- | --- |
| `group` | string |
| `keys` | Array de string |

### crud.orderRequest

| Campo | Tipo |
| --- | --- |
| `keys` | Array de string |

### ddns.Record

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `line` | string |
| `proxied` | boolean |
| `remark` | string |
| `sub` | string |
| `ttl` | integer |
| `type` | string |
| `value` | string |
| `zone` | string |

### ddns.RemoteDeleteResult

| Campo | Tipo |
| --- | --- |
| `deleted` | integer |
| `domain` | string |
| `error` | string |
| `key` | string |
| `type` | string |

### ddns.Task

| Campo | Tipo |
| --- | --- |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `forceInterval` | integer |
| `group` | string |
| `httpTimeout` | integer |
| `interval` | integer |
| `ipv4` | `ipsource.Source` |
| `ipv6` | `ipsource.Source` |
| `key` | string |
| `name` | string |
| `provider` | string |
| `records` | Array de `ddns.Record` |
| `remark` | string |
| `webhook` | `webhook.Config` |

### ddns.recordLayout

| Campo | Tipo |
| --- | --- |
| `group` | string |
| `key` | string |

### ddns.recordsLayoutRequest

| Campo | Tipo |
| --- | --- |
| `records` | Array de `ddns.recordLayout` |

### ddns.remoteDeleteRequest

| Campo | Tipo |
| --- | --- |
| `records` | Array de string |
| `task` | `ddns.Task` |

### dnscreds.Credential

| Campo | Tipo |
| --- | --- |
| `credentials` | `dnsprovider.Credentials` |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `provider` | string |
| `remark` | string |

### dnsprovider.Credentials

| Campo | Tipo |
| --- | --- |
| `extra` | Mapa de string |
| `id` | string |
| `secret` | string |

### dnsprovider.Field

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `label` | string |
| `multiline` | boolean |
| `options` | Array de `dnsprovider.Option` |
| `placeholder` | string |
| `required` | boolean |

### dnsprovider.Meta

| Campo | Tipo |
| --- | --- |
| `docUrl` | string |
| `extra` | Array de `dnsprovider.Field` |
| `idLabel` | string |
| `name` | string |
| `secretLabel` | string |
| `supportsAcme` | boolean |
| `supportsDelete` | boolean |
| `supportsLine` | boolean |
| `supportsProxied` | boolean |
| `supportsRemark` | boolean |
| `title` | string |

### dnsprovider.Option

| Campo | Tipo |
| --- | --- |
| `label` | string |
| `value` | string |

### easytier.Instance

| Campo | Tipo |
| --- | --- |
| `autoFirewall` | boolean |
| `devName` | string |
| `dhcp` | boolean |
| `enable` | boolean |
| `enableExitNode` | boolean |
| `env` | string |
| `exitNodes` | string |
| `extraArgs` | string |
| `group` | string |
| `hostname` | string |
| `ipv4` | string |
| `kcpProxy` | boolean |
| `key` | string |
| `latencyFirst` | boolean |
| `listeners` | string |
| `name` | string |
| `networkName` | string |
| `networkSecret` | string |
| `noTun` | boolean |
| `peers` | string |
| `portForwards` | string |
| `proxyNetworks` | string |
| `quicProxy` | boolean |
| `remark` | string |

### easytier.PeerView

| Campo | Tipo |
| --- | --- |
| `cost` | string |
| `direct` | boolean |
| `ip` | string |
| `latencyMs` | number |
| `loss` | string |
| `name` | string |
| `nat` | string |
| `rx` | string |
| `tunnel` | string |
| `tx` | string |
| `version` | string |

### easytier.SelfView

| Campo | Tipo |
| --- | --- |
| `ip` | string |
| `listeners` | Array de string |
| `name` | string |
| `nat` | string |
| `publicIps` | Array de string |

### easytier.Settings

| Campo | Tipo |
| --- | --- |
| `corePath` | string |
| `installProxy` | string |

### easytier.SettingsView

| Campo | Tipo |
| --- | --- |
| `core` | string |
| `settings` | `easytier.Settings` |

### easytier.StatusView

| Campo | Tipo |
| --- | --- |
| `cli` | string |
| `core` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `name` | string |
| `peers` | Array de `easytier.PeerView` |
| `peersDirect` | integer |
| `self` | `easytier.SelfView` |
| `status` | string |
| `version` | string |

### events.TypeInfo

| Campo | Tipo |
| --- | --- |
| `level` | string |
| `name` | string |
| `type` | string |

### filebrowser.Instance

| Campo | Tipo |
| --- | --- |
| `accessUrls` | Array de string |
| `adminPassword` | string |
| `adminUser` | string |
| `authMethod` | string |
| `baseUrl` | string |
| `disableWebDav` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `listenIp` | string |
| `locale` | string |
| `name` | string |
| `port` | integer |
| `proxyHeader` | string |
| `remark` | string |
| `sources` | Array de `filebrowser.Source` |
| `tokenHours` | integer |
| `trustProxyHeaders` | boolean |

### filebrowser.Source

| Campo | Tipo |
| --- | --- |
| `name` | string |
| `path` | string |
| `readOnly` | boolean |

### frp.BinaryView

| Campo | Tipo |
| --- | --- |
| `binary` | string |
| `error` | string |
| `version` | string |

### frp.Client

| Campo | Tipo |
| --- | --- |
| `access` | `frp.ClientAccess` |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `key` | string |
| `name` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientAccess

| Campo | Tipo |
| --- | --- |
| `httpPort` | integer |
| `httpScheme` | string |
| `httpsPort` | integer |
| `subdomainHost` | string |

### frp.ClientProxyStatus

| Campo | Tipo |
| --- | --- |
| `err` | string |
| `localAddr` | string |
| `name` | string |
| `plugin` | string |
| `remoteAddr` | string |
| `status` | string |
| `type` | string |

### frp.ClientSettings

| Campo | Tipo |
| --- | --- |
| `extraConfig` | string |
| `protocol` | string |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `serverAddr` | string |
| `serverPort` | integer |
| `token` | string |
| `user` | string |

### frp.ClientStatus

| Campo | Tipo |
| --- | --- |
| `error` | string |
| `proxies` | Array de `frp.ClientProxyStatus` |
| `running` | boolean |

### frp.ConnSource

| Campo | Tipo |
| --- | --- |
| `count` | integer |
| `first` | Hora (RFC 3339) |
| `ip` | string |
| `last` | Hora (RFC 3339) |

### frp.ImportRequest

| Campo | Tipo |
| --- | --- |
| `apply` | boolean |
| `content` | string |
| `name` | string |
| `proxyMode` | string |
| `role` | string |
| `target` | string |

### frp.ImportResponse

| Campo | Tipo |
| --- | --- |
| `added` | integer |
| `applied` | boolean |
| `client` | `frp.ClientSettings` |
| `key` | string |
| `proxies` | Array de `frp.Proxy` |
| `role` | string |
| `server` | `frp.ServerSettings` |
| `warnings` | Array de string |

### frp.Proxy

| Campo | Tipo |
| --- | --- |
| `client` | string |
| `customDomains` | Array de string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `localIp` | string |
| `localPort` | integer |
| `name` | string |
| `remark` | string |
| `remotePort` | integer |
| `secretKey` | string |
| `subdomain` | string |
| `type` | string |
| `useCompression` | boolean |
| `useEncryption` | boolean |

### frp.ProxyConnStats

| Campo | Tipo |
| --- | --- |
| `last` | Hora (RFC 3339) |
| `lastMinute` | integer |
| `minutes` | Array de integer |
| `recent` | integer |
| `sources` | Array de `frp.ConnSource` |
| `total` | integer |

### frp.Server

| Campo | Tipo |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `enable` | boolean |
| `extraConfig` | string |
| `group` | string |
| `ipDenyList` | Array de string |
| `ipDenySets` | Array de string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `kcpBindPort` | integer |
| `key` | string |
| `name` | string |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `remark` | string |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerClientStatus

| Campo | Tipo |
| --- | --- |
| `clientId` | string |
| `clientIp` | string |
| `disconnectedAt` | integer |
| `firstConnectedAt` | integer |
| `hostname` | string |
| `lastConnectedAt` | integer |
| `online` | boolean |
| `runId` | string |
| `user` | string |
| `version` | string |

### frp.ServerProxyStatus

| Campo | Tipo |
| --- | --- |
| `clientVersion` | string |
| `conns` | `frp.ProxyConnStats` |
| `curConns` | integer |
| `domains` | Array de string |
| `lastCloseTime` | string |
| `lastStartTime` | string |
| `name` | string |
| `remotePort` | integer |
| `status` | string |
| `todayTrafficIn` | integer |
| `todayTrafficOut` | integer |
| `type` | string |
| `user` | string |

### frp.ServerSettings

| Campo | Tipo |
| --- | --- |
| `allowPorts` | string |
| `autoFirewall` | boolean |
| `bindAddr` | string |
| `bindPort` | integer |
| `dashboardAddr` | string |
| `dashboardPort` | integer |
| `dashboardPwd` | string |
| `dashboardUser` | string |
| `extraConfig` | string |
| `ipDenyList` | Array de string |
| `ipDenySets` | Array de string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `kcpBindPort` | integer |
| `proxyBindAddr` | string |
| `quicBindPort` | integer |
| `quicKeepalivePeriod` | integer |
| `quicMaxIdleTimeout` | integer |
| `quicMaxIncomingStreams` | integer |
| `subdomainHost` | string |
| `token` | string |
| `vhostHttpPort` | integer |
| `vhostHttpsPort` | integer |

### frp.ServerStatus

| Campo | Tipo |
| --- | --- |
| `clientList` | Array de `frp.ServerClientStatus` |
| `clients` | integer |
| `clientsSupported` | boolean |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `proxyList` | Array de `frp.ServerProxyStatus` |
| `running` | boolean |
| `timelineStart` | integer |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.ServerSummary

| Campo | Tipo |
| --- | --- |
| `clients` | integer |
| `curConns` | integer |
| `error` | string |
| `proxies` | integer |
| `running` | boolean |
| `totalTrafficIn` | integer |
| `totalTrafficOut` | integer |
| `version` | string |

### frp.Settings

| Campo | Tipo |
| --- | --- |
| `frpcPath` | string |
| `frpsPath` | string |

### frp.SettingsView

| Campo | Tipo |
| --- | --- |
| `frpc` | `frp.BinaryView` |
| `frps` | `frp.BinaryView` |
| `settings` | `frp.Settings` |

### frp.StatusView

| Campo | Tipo |
| --- | --- |
| `clients` | Mapa de `frp.ClientStatus` |
| `servers` | Mapa de `frp.ServerSummary` |

### geoip.ASNResult

| Campo | Tipo |
| --- | --- |
| `number` | integer |
| `org` | string |

### geoip.Info

| Campo | Tipo |
| --- | --- |
| `buildTime` | Hora (RFC 3339) |
| `city` | boolean |
| `loaded` | boolean |
| `size` | integer |
| `type` | string |

### guard.AllowHostStatus

| Campo | Tipo |
| --- | --- |
| `addresses` | Array de string |
| `error` | string |
| `host` | string |
| `updatedAt` | Hora (RFC 3339) |

### guard.BanView

| Campo | Tipo |
| --- | --- |
| `count` | integer |
| `created` | Hora (RFC 3339) |
| `jail` | string |
| `key` | string |
| `reason` | string |
| `source` | string |
| `until` | Hora (RFC 3339) |

### guard.FirewallStatus

| Campo | Tipo |
| --- | --- |
| `active` | boolean |
| `backend` | string |
| `checkedAt` | Hora (RFC 3339) |
| `dropped` | Mapa de integer |
| `enabled` | boolean |
| `error` | string |
| `hits` | Mapa de integer |
| `openPorts` | integer |
| `reason` | string |
| `redirect` | boolean |
| `trapPorts` | string |
| `trapSkipped` | Array de integer |
| `version` | string |

### guard.Jail

| Campo | Tipo |
| --- | --- |
| `anyStatus` | boolean |
| `banTime` | integer |
| `enable` | boolean |
| `filter` | string |
| `findTime` | integer |
| `group` | string |
| `ignore` | string |
| `key` | string |
| `maxRetry` | integer |
| `name` | string |
| `observe` | boolean |
| `preset` | string |
| `remark` | string |
| `source` | string |
| `target` | string |
| `unknownHost` | boolean |

### guard.Platform

| Campo | Tipo |
| --- | --- |
| `docker` | boolean |
| `inDocker` | boolean |
| `journal` | boolean |
| `os` | string |

### guard.ScanSettings

| Campo | Tipo |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `excludePorts` | string |
| `ipv6Strict` | boolean |
| `threshold` | integer |

### guard.Settings

| Campo | Tipo |
| --- | --- |
| `banSeconds` | integer |
| `firewall` | boolean |
| `ignoreList` | Array de string |
| `ignorePrivate` | boolean |
| `increment` | boolean |
| `maxBanSeconds` | integer |
| `scan` | `guard.ScanSettings` |
| `trap` | `guard.TrapSettings` |

### guard.Status

| Campo | Tipo |
| --- | --- |
| `allowHosts` | Array de `guard.AllowHostStatus` |
| `bans` | integer |
| `firewall` | `guard.FirewallStatus` |
| `platform` | `guard.Platform` |
| `userTrapPorts` | Array de integer |

### guard.TestResult

| Campo | Tipo |
| --- | --- |
| `host` | string |
| `ignored` | boolean |
| `kind` | string |
| `line` | string |
| `matched` | boolean |

### guard.TrapSettings

| Campo | Tipo |
| --- | --- |
| `banSeconds` | integer |
| `enable` | boolean |
| `ports` | string |

### guard.banRequest

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `reason` | string |
| `seconds` | integer |

### guard.testRequest

| Campo | Tipo |
| --- | --- |
| `filter` | string |
| `ignore` | string |
| `lines` | string |
| `source` | string |
| `target` | string |

### hooktest.Result

| Campo | Tipo |
| --- | --- |
| `missingStunRules` | Array de string |
| `script` | `script.Trial` |
| `vars` | Array de `hooktest.Var` |
| `webhook` | `webhook.Trial` |

### hooktest.Var

| Campo | Tipo |
| --- | --- |
| `name` | string |
| `sample` | boolean |
| `value` | string |

### ipsource.DHCPv6Device

| Campo | Tipo |
| --- | --- |
| `address` | string |
| `addrs` | Array de string |
| `duid` | string |
| `hostname` | string |
| `interface` | string |

### ipsource.Source

| Campo | Tipo |
| --- | --- |
| `command` | string |
| `duid` | string |
| `enable` | boolean |
| `interface` | string |
| `regex` | string |
| `type` | string |
| `urls` | Array de string |

### knock.Counters

| Campo | Tipo |
| --- | --- |
| `accepted` | integer |
| `ignored` | integer |
| `rejected` | integer |

### knock.FirewallStatus

| Campo | Tipo |
| --- | --- |
| `active` | boolean |
| `allowed` | integer |
| `backend` | string |
| `checkedAt` | Hora (RFC 3339) |
| `dropped` | integer |
| `error` | string |
| `needed` | boolean |
| `noIPv6` | boolean |
| `ports` | Array de string |
| `reason` | string |
| `version` | string |

### knock.GrantView

| Campo | Tipo |
| --- | --- |
| `addr` | string |
| `identity` | string |
| `ports` | Array de string |
| `rule` | string |
| `ruleName` | string |
| `site` | string |
| `siteName` | string |
| `source` | string |
| `until` | Hora (RFC 3339) |
| `user` | string |

### knock.Identity

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `hmacKey` | string |
| `id` | string |
| `name` | string |
| `remark` | string |

### knock.Rule

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `encKey` | string |
| `firewall` | boolean |
| `group` | string |
| `hmacKey` | string |
| `hmacType` | string |
| `identities` | Array de `knock.Identity` |
| `key` | string |
| `maxTimeout` | integer |
| `name` | string |
| `ports` | Array de string |
| `remark` | string |
| `requireAddr` | boolean |
| `sharedKeyOff` | boolean |
| `singleAddr` | boolean |
| `timeout` | integer |
| `user` | string |

### knock.Settings

| Campo | Tipo |
| --- | --- |
| `allowLan` | boolean |
| `allowList` | Array de string |
| `autoFirewall` | boolean |
| `maxAge` | integer |
| `port` | integer |

### knock.Status

| Campo | Tipo |
| --- | --- |
| `counters` | `knock.Counters` |
| `firewall` | `knock.FirewallStatus` |
| `grants` | Array de `knock.GrantView` |
| `listenError` | string |
| `listening` | boolean |
| `now` | Hora (RFC 3339) |
| `openStatus` | string |
| `os` | string |
| `port` | integer |

### knock.revokeRequest

| Campo | Tipo |
| --- | --- |
| `addr` | string |
| `rule` | string |

### mailer.Channel

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `name` | string |
| `to` | string |

### netbird.ConnView

| Campo | Tipo |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `url` | string |

### netbird.Instance

| Campo | Tipo |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `blockInbound` | boolean |
| `daemonAddr` | string |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `localForwarding` | boolean |
| `manageDaemon` | boolean |
| `managementUrl` | string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `serverRoutes` | boolean |
| `setupKey` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### netbird.PeerView

| Campo | Tipo |
| --- | --- |
| `connType` | string |
| `fqdn` | string |
| `ips` | Array de string |
| `lastSeen` | Hora (RFC 3339) |
| `latencyMs` | number |
| `name` | string |
| `online` | boolean |
| `relay` | string |
| `routes` | Array de string |
| `rxBytes` | integer |
| `status` | string |
| `txBytes` | integer |

### netbird.SelfView

| Campo | Tipo |
| --- | --- |
| `fqdn` | string |
| `ips` | Array de string |
| `kernel` | boolean |
| `name` | string |
| `wgPort` | integer |

### netbird.Settings

| Campo | Tipo |
| --- | --- |
| `installProxy` | string |
| `netbirdPath` | string |

### netbird.SettingsView

| Campo | Tipo |
| --- | --- |
| `cli` | string |
| `defaultManagementUrl` | string |
| `settings` | `netbird.Settings` |

### netbird.StatusView

| Campo | Tipo |
| --- | --- |
| `authCode` | string |
| `authUrl` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `daemonStatus` | string |
| `enable` | boolean |
| `error` | string |
| `key` | string |
| `management` | `netbird.ConnView` |
| `name` | string |
| `peers` | Array de `netbird.PeerView` |
| `peersConnected` | integer |
| `relaysTotal` | integer |
| `relaysUp` | integer |
| `self` | `netbird.SelfView` |
| `signal` | `netbird.ConnView` |
| `version` | string |

### nettools.Request

| Campo | Tipo |
| --- | --- |
| `cidr` | string |
| `count` | integer |
| `ports` | string |
| `seconds` | integer |
| `server` | string |
| `target` | string |
| `tool` | string |
| `type` | string |
| `url` | string |

### nettools.Settings

| Campo | Tipo |
| --- | --- |
| `deny` | Array de string |

### nettools.Task

| Campo | Tipo |
| --- | --- |
| `error` | string |
| `finished` | Hora (RFC 3339) |
| `id` | string |
| `lines` | Array de string |
| `result` | Qualquer |
| `started` | Hora (RFC 3339) |
| `status` | string |
| `title` | string |
| `tool` | string |

### notify.Channel

| Campo | Tipo |
| --- | --- |
| `cipherKey` | string |
| `cipherMode` | string |
| `enable` | boolean |
| `from` | string |
| `fromName` | string |
| `group` | string |
| `host` | string |
| `insecureSkipVerify` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `port` | integer |
| `proxy` | string |
| `remark` | string |
| `secret` | string |
| `security` | string |
| `target` | string |
| `url` | string |
| `user` | string |
| `webhook` | `webhook.Config` |

### notify.Record

| Campo | Tipo |
| --- | --- |
| `attempts` | integer |
| `backfill` | boolean |
| `channel` | string |
| `error` | string |
| `ok` | boolean |
| `queued` | boolean |
| `rid` | string |
| `rule` | string |
| `time` | Hora (RFC 3339) |
| `title` | string |
| `type` | string |

### notify.Rule

| Campo | Tipo |
| --- | --- |
| `channels` | Array de string |
| `enable` | boolean |
| `events` | Array de string |
| `group` | string |
| `key` | string |
| `minLevel` | string |
| `name` | string |
| `silence` | integer |

### notify.Settings

| Campo | Tipo |
| --- | --- |
| `backfillHours` | integer |
| `proxy` | string |
| `retries` | integer |

### notify.pendingView

| Campo | Tipo |
| --- | --- |
| `attempts` | integer |
| `channel` | string |
| `error` | string |
| `id` | string |
| `nextTry` | Hora (RFC 3339) |
| `queued` | Hora (RFC 3339) |
| `rule` | string |
| `title` | string |
| `type` | string |

### notify.testWebhookReq

| Campo | Tipo |
| --- | --- |
| `proxy` | string |
| `webhook` | `webhook.Config` |

### ntfy.Server

| Campo | Tipo |
| --- | --- |
| `adminPassword` | string |
| `adminUser` | string |
| `baseUrl` | string |
| `behindProxy` | boolean |
| `enable` | boolean |
| `extraConfig` | string |
| `listenIp` | string |
| `port` | integer |
| `remark` | string |
| `token` | string |

### perf.AlertState

| Campo | Tipo |
| --- | --- |
| `firedAt` | integer |
| `level` | string |
| `name` | string |
| `rule` | string |
| `since` | integer |
| `state` | string |
| `subject` | string |
| `target` | string |
| `value` | number |

### perf.MetricDef

| Campo | Tipo |
| --- | --- |
| `id` | string |
| `label` | string |
| `max` | number |
| `scope` | string |
| `unit` | string |
| `window` | boolean |

### perf.Overview

| Campo | Tipo |
| --- | --- |
| `latest` | `perf.Point` |
| `range` | string |
| `series` | Array de `perf.Point` |
| `step` | integer |

### perf.Point

| Campo | Tipo |
| --- | --- |
| `childCpu` | number |
| `childCpuMax` | number |
| `childRss` | number |
| `cpu` | number |
| `cpuMax` | number |
| `disk` | number |
| `goroutines` | number |
| `load1` | number |
| `mem` | number |
| `procCpu` | number |
| `procCpuMax` | number |
| `procFds` | number |
| `procRss` | number |
| `t` | integer |

### perf.ProcSample

| Campo | Tipo |
| --- | --- |
| `cpu` | number |
| `rss` | number |
| `t` | integer |

### perf.ProcessView

| Campo | Tipo |
| --- | --- |
| `cpu` | number |
| `module` | string |
| `name` | string |
| `pid` | integer |
| `program` | string |
| `restarts` | integer |
| `rss` | integer |
| `samples` | Array de `perf.ProcSample` |
| `since` | Hora (RFC 3339) |
| `threads` | integer |

### perf.Rule

| Campo | Tipo |
| --- | --- |
| `duration` | integer |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `level` | string |
| `metric` | string |
| `minRequests` | integer |
| `name` | string |
| `op` | string |
| `remark` | string |
| `sites` | Array de string |
| `threshold` | number |

### perf.SiteView

| Campo | Tipo |
| --- | --- |
| `active` | integer |
| `err5xx` | number |
| `key` | string |
| `latencies` | integer |
| `name` | string |
| `p95` | number |
| `qps` | number |
| `requests` | integer |
| `upstreams` | Array de `perf.UpstreamView` |

### perf.UpstreamView

| Campo | Tipo |
| --- | --- |
| `conns` | integer |
| `healthy` | boolean |
| `key` | string |
| `route` | string |
| `url` | string |

### portforward.Rule

| Campo | Tipo |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array de string |
| `ipDenySets` | Array de string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `mode` | string |
| `name` | string |
| `protocols` | Array de string |
| `proxyProtocol` | string |
| `remark` | string |
| `targetAddresses` | Array de string |
| `targetPorts` | string |
| `udpSessionTimeout` | integer |
| `upstreamProxy` | string |

### proc.State

| Campo | Tipo |
| --- | --- |
| `error` | string |
| `lastExit` | string |
| `pid` | integer |
| `restarts` | integer |
| `running` | boolean |
| `since` | Hora (RFC 3339) |

### protoroute.HeaderMatch

| Campo | Tipo |
| --- | --- |
| `name` | string |
| `value` | string |

### protoroute.Route

| Campo | Tipo |
| --- | --- |
| `alpn` | Array de string |
| `disabled` | boolean |
| `domains` | Array de string |
| `headers` | Array de `protoroute.HeaderMatch` |
| `knock` | string |
| `name` | string |
| `protocol` | string |
| `proxyProtocol` | string |
| `targetAddresses` | Array de string |
| `targetPort` | integer |
| `targetWeb` | string |

### protoroute.Rule

| Campo | Tipo |
| --- | --- |
| `autoFirewall` | boolean |
| `enable` | boolean |
| `group` | string |
| `ipDenyList` | Array de string |
| `ipDenySets` | Array de string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `key` | string |
| `knock` | string |
| `listenAddress` | string |
| `listenPorts` | string |
| `maxConnections` | integer |
| `maxConnsPerSource` | integer |
| `name` | string |
| `protocols` | Array de string |
| `proxyProtocol` | string |
| `remark` | string |
| `routes` | Array de `protoroute.Route` |
| `sniffTimeout` | number |
| `targetAddresses` | Array de string |
| `targetPorts` | string |
| `targetWeb` | string |
| `upstreamProxy` | string |

### rclone.Mount

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `extraArgs` | string |
| `group` | string |
| `key` | string |
| `mountMode` | string |
| `mountPoint` | string |
| `name` | string |
| `options` | `rclone.Options` |
| `password` | string |
| `preset` | string |
| `readOnly` | boolean |
| `remark` | string |
| `rootPath` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |
| `vendor` | string |

### rclone.Options

| Campo | Tipo |
| --- | --- |
| `allowNonEmpty` | boolean |
| `allowOther` | boolean |
| `attrTimeout` | string |
| `bufferSize` | string |
| `dirCacheTime` | string |
| `gid` | string |
| `networkMode` | boolean |
| `noModTime` | boolean |
| `readAhead` | string |
| `readChunkSize` | string |
| `uid` | string |
| `umask` | string |
| `vfsCacheMaxAge` | string |
| `vfsCacheMaxSize` | string |
| `vfsCacheMode` | string |
| `volName` | string |

### script.Trial

| Campo | Tipo |
| --- | --- |
| `durationMs` | integer |
| `error` | string |
| `exitCode` | integer |
| `ok` | boolean |
| `output` | string |
| `timedOut` | boolean |
| `truncated` | boolean |

### sitediag.Check

| Campo | Tipo |
| --- | --- |
| `at` | Hora (RFC 3339) |
| `durationMs` | integer |
| `evidence` | Array de `sitediag.Evidence` |
| `id` | string |
| `links` | Array de `sitediag.Link` |
| `status` | string |

### sitediag.Evidence

| Campo | Tipo |
| --- | --- |
| `code` | string |
| `params` | Mapa de string |
| `status` | string |

### sitediag.External

| Campo | Tipo |
| --- | --- |
| `configured` | boolean |
| `evidence` | Array de `sitediag.Evidence` |

### sitediag.Link

| Campo | Tipo |
| --- | --- |
| `kind` | string |
| `query` | string |

### sitediag.Report

| Campo | Tipo |
| --- | --- |
| `checks` | Array de `sitediag.Check` |
| `domain` | string |
| `domains` | Array de string |
| `external` | `sitediag.External` |
| `finishedAt` | Hora (RFC 3339) |
| `listener` | string |
| `site` | string |
| `startedAt` | Hora (RFC 3339) |
| `status` | string |
| `trust` | Array de string |
| `vantage` | string |

### ssl.ACMEConfig

| Campo | Tipo |
| --- | --- |
| `ca` | string |
| `challenge` | string |
| `credentialKey` | string |
| `credentials` | `dnsprovider.Credentials` |
| `directoryUrl` | string |
| `disableAuthoritativeCheck` | boolean |
| `disableCname` | boolean |
| `domains` | Array de string |
| `eabHmac` | string |
| `eabKid` | string |
| `email` | string |
| `httpPort` | integer |
| `keyType` | string |
| `network` | string |
| `profile` | string |
| `propagationTimeout` | integer |
| `provider` | string |
| `resolvers` | Array de string |
| `skipPropagationCheck` | boolean |
| `zone` | string |

### ssl.Cert

| Campo | Tipo |
| --- | --- |
| `acme` | `ssl.ACMEConfig` |
| `certFile` | string |
| `certPem` | string |
| `certUrl` | string |
| `deploys` | Array de `ssl.Deploy` |
| `enable` | boolean |
| `fnosDomain` | string |
| `group` | string |
| `issuedProfile` | string |
| `issuerPem` | string |
| `key` | string |
| `keyFile` | string |
| `keyPem` | string |
| `keyUrl` | string |
| `mapping` | `ssl.Mapping` |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Hora (RFC 3339) |
| `urlHeaders` | string |
| `urlProxy` | string |

### ssl.CertMatch

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `name` | string |

### ssl.Deploy

| Campo | Tipo |
| --- | --- |
| `certName` | string |
| `command` | string |
| `connection` | string |
| `containers` | Array de string |
| `deployedAt` | Hora (RFC 3339) |
| `deployedHash` | string |
| `dir` | string |
| `enable` | boolean |
| `keyName` | string |
| `remark` | string |
| `type` | string |

### ssl.Mapping

| Campo | Tipo |
| --- | --- |
| `dir` | string |
| `enable` | boolean |
| `script` | string |

### ssl.testScriptReq

| Campo | Tipo |
| --- | --- |
| `mapping` | `ssl.Mapping` |
| `remark` | string |

### storage.Mount

| Campo | Tipo |
| --- | --- |
| `domain` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `name` | string |
| `password` | string |
| `path` | string |
| `readOnly` | boolean |
| `remark` | string |
| `skipVerify` | boolean |
| `type` | string |
| `url` | string |
| `username` | string |

### storage.MountInfo

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `readOnly` | boolean |
| `type` | string |

### stun.Bind

| Campo | Tipo |
| --- | --- |
| `interface` | string |
| `ip` | string |
| `mode` | string |
| `regex` | string |

### stun.Rule

| Campo | Tipo |
| --- | --- |
| `autoFirewall` | boolean |
| `autoRetry` | boolean |
| `bind` | `stun.Bind` |
| `disableCheck` | boolean |
| `disableForward` | boolean |
| `enable` | boolean |
| `group` | string |
| `heartbeatInterval` | integer |
| `ipDenyList` | Array de string |
| `ipDenySets` | Array de string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `keepAliveServers` | Array de string |
| `key` | string |
| `knock` | string |
| `localPort` | integer |
| `maxConnections` | integer |
| `name` | string |
| `natpmp` | boolean |
| `natpmpGateway` | string |
| `protocol` | string |
| `remark` | string |
| `retryInterval` | integer |
| `script` | string |
| `scriptEnable` | boolean |
| `stunServers` | Array de string |
| `stunTimeout` | integer |
| `targetAddresses` | Array de string |
| `targetPort` | integer |
| `udpSessionTimeout` | integer |
| `upnp` | boolean |
| `upnpControlUrl` | string |
| `upnpGateway` | string |
| `upnpInternalPort` | integer |
| `upnpLocalHost` | string |
| `useGlobalServers` | boolean |
| `useGlobalWebhook` | boolean |
| `webhook` | `webhook.Config` |
| `webhookOnlyOnChange` | boolean |

### stun.testHookReq

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `name` | string |
| `script` | string |
| `target` | string |
| `webhook` | `webhook.Config` |

### tailscale.Instance

| Campo | Tipo |
| --- | --- |
| `acceptDns` | boolean |
| `acceptRoutes` | boolean |
| `advertiseExitNode` | boolean |
| `advertiseRoutes` | Array de string |
| `advertiseTags` | Array de string |
| `apiClientId` | string |
| `apiClientSecret` | string |
| `authKey` | string |
| `autoFirewall` | boolean |
| `daemonEnv` | string |
| `daemonExtraArgs` | string |
| `deletedServices` | Array de string |
| `enable` | boolean |
| `extraUpArgs` | string |
| `group` | string |
| `hostname` | string |
| `key` | string |
| `legacyStateDir` | boolean |
| `loginServer` | string |
| `manageDaemon` | boolean |
| `managedDefinitions` | Mapa de `tailscale.managedDefinition` |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `retiredServices` | Array de string |
| `serves` | Array de `tailscale.ServeRule` |
| `services` | Array de `tailscale.Service` |
| `socket` | string |
| `socks5` | string |
| `stateDir` | string |
| `userspace` | boolean |

### tailscale.PeerView

| Campo | Tipo |
| --- | --- |
| `active` | boolean |
| `curAddr` | string |
| `dnsName` | string |
| `exitNode` | boolean |
| `exitNodeOption` | boolean |
| `ips` | Array de string |
| `lastSeen` | Hora (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `os` | string |
| `relay` | string |
| `routes` | Array de string |
| `rxBytes` | integer |
| `tags` | Array de string |
| `txBytes` | integer |

### tailscale.PendingDefinition

| Campo | Tipo |
| --- | --- |
| `error` | string |
| `name` | string |

### tailscale.ServeApplied

| Campo | Tipo |
| --- | --- |
| `funnel` | boolean |
| `host` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `target` | string |

### tailscale.ServeRule

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |

### tailscale.ServeRuleView

| Campo | Tipo |
| --- | --- |
| `active` | boolean |
| `enable` | boolean |
| `error` | string |
| `funnel` | boolean |
| `id` | string |
| `path` | string |
| `port` | integer |
| `proto` | string |
| `remark` | string |
| `target` | string |
| `url` | string |

### tailscale.ServeView

| Campo | Tipo |
| --- | --- |
| `applied` | Array de `tailscale.ServeApplied` |
| `busy` | boolean |
| `dnsName` | string |
| `error` | string |
| `rules` | Array de `tailscale.ServeRuleView` |
| `running` | boolean |

### tailscale.Service

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `endpoints` | Array de `tailscale.ServiceEndpoint` |
| `id` | string |
| `name` | string |
| `remark` | string |
| `tags` | Array de string |

### tailscale.ServiceEndpoint

| Campo | Tipo |
| --- | --- |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |

### tailscale.ServiceEndpointView

| Campo | Tipo |
| --- | --- |
| `active` | boolean |
| `port` | integer |
| `proto` | string |
| `proxyProtocol` | integer |
| `target` | string |
| `url` | string |

### tailscale.ServiceView

| Campo | Tipo |
| --- | --- |
| `definition` | string |
| `definitionError` | string |
| `definitionMismatch` | boolean |
| `enable` | boolean |
| `endpoints` | Array de `tailscale.ServiceEndpointView` |
| `error` | string |
| `externalTags` | Array de string |
| `id` | string |
| `ips` | Array de string |
| `name` | string |
| `remark` | string |
| `state` | string |
| `tags` | Array de string |

### tailscale.ServicesView

| Campo | Tipo |
| --- | --- |
| `autoDefine` | boolean |
| `busy` | boolean |
| `definitionError` | string |
| `error` | string |
| `foreign` | Array de string |
| `httpsReady` | boolean |
| `pendingDefinitions` | Array de `tailscale.PendingDefinition` |
| `running` | boolean |
| `services` | Array de `tailscale.ServiceView` |
| `tagSuggestions` | Array de string |
| `tagged` | boolean |

### tailscale.Settings

| Campo | Tipo |
| --- | --- |
| `installProxy` | string |
| `tailscalePath` | string |
| `tailscaledPath` | string |

### tailscale.SettingsView

| Campo | Tipo |
| --- | --- |
| `cli` | string |
| `settings` | `tailscale.Settings` |

### tailscale.StatusView

| Campo | Tipo |
| --- | --- |
| `authUrl` | string |
| `backendState` | string |
| `cli` | string |
| `daemon` | `proc.State` |
| `enable` | boolean |
| `error` | string |
| `health` | Array de string |
| `key` | string |
| `magicDnsSuffix` | string |
| `name` | string |
| `peers` | Array de `tailscale.PeerView` |
| `self` | `tailscale.PeerView` |
| `tailnet` | string |
| `version` | string |

### tailscale.managedDefinition

| Campo | Tipo |
| --- | --- |
| `id` | string |
| `tags` | Array de string |

### thirdauth.Provider

| Campo | Tipo |
| --- | --- |
| `clientId` | string |
| `clientSecret` | string |
| `identityClaim` | string |
| `issuer` | string |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `type` | string |

### uptime.Incident

| Campo | Tipo |
| --- | --- |
| `afterMaintenance` | boolean |
| `monitor` | string |
| `name` | string |
| `notified` | boolean |
| `reason` | string |
| `state` | string |
| `suppressed` | boolean |
| `time` | Hora (RFC 3339) |

### uptime.Monitor

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `expectStatus` | string |
| `group` | string |
| `ignoreTLS` | boolean |
| `interval` | integer |
| `key` | string |
| `keyword` | string |
| `method` | string |
| `name` | string |
| `notify` | boolean |
| `remark` | string |
| `retries` | integer |
| `target` | string |
| `timeout` | integer |
| `type` | string |

### uptime.Result

| Campo | Tipo |
| --- | --- |
| `code` | integer |
| `err` | string |
| `ms` | integer |
| `ok` | boolean |

### uptime.Sample

| Campo | Tipo |
| --- | --- |
| `code` | integer |
| `err` | string |
| `k` | string |
| `m` | boolean |
| `ms` | integer |
| `ok` | boolean |
| `t` | Hora (RFC 3339) |

### uptime.SamplesResp

| Campo | Tipo |
| --- | --- |
| `samples` | Array de `uptime.Sample` |
| `truncated` | boolean |

### uptime.Settings

| Campo | Tipo |
| --- | --- |
| `concurrency` | integer |
| `enable` | boolean |
| `maxStorageMB` | integer |
| `retentionDays` | integer |

### uptime.StatusSummary

| Campo | Tipo |
| --- | --- |
| `activeWindows` | Array de string |
| `down` | integer |
| `enable` | boolean |
| `offset` | string |
| `paused` | integer |
| `running` | boolean |
| `storageBytes` | integer |
| `timezone` | string |
| `total` | integer |
| `up` | integer |

### uptime.Window

| Campo | Tipo |
| --- | --- |
| `days` | Array de integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `key` | string |
| `kind` | string |
| `monitors` | Array de string |
| `name` | string |
| `remark` | string |
| `start` | string |

### waf.Instance

| Campo | Tipo |
| --- | --- |
| `bodyLimitAction` | string |
| `bodyLimitMB` | integer |
| `enable` | boolean |
| `group` | string |
| `inboundThreshold` | integer |
| `key` | string |
| `mode` | string |
| `name` | string |
| `outboundThreshold` | integer |
| `paranoia` | integer |
| `regexPrefilter` | boolean |
| `remark` | string |
| `ruleSets` | Array de `waf.RuleSet` |
| `safeline` | `waf.SafeLine` |
| `skipBodyPaths` | string |
| `webdav` | boolean |

### waf.RuleSet

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `exclude` | boolean |
| `param` | string |
| `remark` | string |
| `type` | string |

### waf.SafeLine

| Campo | Tipo |
| --- | --- |
| `addr` | string |
| `bodyLimitKB` | integer |
| `enable` | boolean |
| `failClosed` | boolean |
| `timeoutMs` | integer |

### webauthn.Credential

| Campo | Tipo |
| --- | --- |
| `createdAt` | Hora (RFC 3339) |
| `id` | string |
| `lastUsed` | Hora (RFC 3339) |
| `name` | string |
| `rpId` | string |
| `signCount` | integer |
| `x` | string |
| `y` | string |

### webhook.Config

| Campo | Tipo |
| --- | --- |
| `body` | string |
| `enable` | boolean |
| `headers` | Array de string |
| `insecureSkipVerify` | boolean |
| `method` | string |
| `proxy` | string |
| `successContent` | Array de string |
| `timeout` | integer |
| `url` | string |

### webhook.Trial

| Campo | Tipo |
| --- | --- |
| `body` | string |
| `durationMs` | integer |
| `error` | string |
| `headers` | Array de string |
| `method` | string |
| `ok` | boolean |
| `response` | string |
| `status` | integer |
| `url` | string |

### webpage.CheckReport

| Campo | Tipo |
| --- | --- |
| `pageTitle` | string |
| `placeholders` | Array de string |
| `removed` | Array de string |
| `size` | integer |
| `warnings` | Array de string |

### webservice.AuthUser

| Campo | Tipo |
| --- | --- |
| `displayName` | string |
| `email` | string |
| `groups` | Array de string |
| `id` | string |
| `name` | string |
| `passkeys` | Array de `webauthn.Credential` |
| `password` | string |
| `remark` | string |
| `totpSecret` | string |

### webservice.BackendTimeouts

| Campo | Tipo |
| --- | --- |
| `connect` | integer |
| `responseHeader` | integer |
| `tlsHandshake` | integer |

### webservice.BanInfo

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `manual` | boolean |
| `permanent` | boolean |
| `reason` | string |
| `source` | string |
| `until` | Hora (RFC 3339) |

### webservice.CacheConfig

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `maxMb` | integer |
| `rules` | Array de `webservice.CacheRule` |
| `ttl` | integer |

### webservice.CacheRule

| Campo | Tipo |
| --- | --- |
| `noCache` | boolean |
| `override` | boolean |
| `path` | string |
| `ttl` | integer |

### webservice.CacheStatsView

| Campo | Tipo |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |

### webservice.CertImpact

| Campo | Tipo |
| --- | --- |
| `cert` | string |
| `revision` | string |
| `sites` | Array de `webservice.CertImpactSite` |

### webservice.CertImpactSite

| Campo | Tipo |
| --- | --- |
| `alternative` | `ssl.CertMatch` |
| `default` | boolean |
| `domain` | string |
| `enabled` | boolean |
| `listener` | string |
| `listenerName` | string |
| `site` | string |
| `siteName` | string |

### webservice.ClientTimeouts

| Campo | Tipo |
| --- | --- |
| `readIdle` | integer |
| `writeIdle` | integer |

### webservice.ConnView

| Campo | Tipo |
| --- | --- |
| `down` | integer |
| `durationMs` | integer |
| `end` | Hora (RFC 3339) |
| `host` | string |
| `id` | string |
| `ip` | string |
| `method` | string |
| `path` | string |
| `peer` | string |
| `port` | integer |
| `proto` | string |
| `result` | string |
| `start` | Hora (RFC 3339) |
| `up` | integer |
| `websocket` | boolean |

### webservice.ConnsView

| Campo | Tipo |
| --- | --- |
| `active` | Array de `webservice.ConnView` |
| `closed` | integer |
| `history` | Array de `webservice.ConnView` |
| `matched` | integer |
| `total` | integer |

### webservice.ECHKey

| Campo | Tipo |
| --- | --- |
| `config` | string |
| `created` | string |
| `id` | integer |
| `privateKey` | string |
| `publicName` | string |

### webservice.ECHSettings

| Campo | Tipo |
| --- | --- |
| `configList` | string |
| `enable` | boolean |
| `keys` | Array de `webservice.ECHKey` |
| `publicName` | string |

### webservice.ErrorPage

| Campo | Tipo |
| --- | --- |
| `file` | string |
| `html` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `source` | string |
| `updatedAt` | Hora (RFC 3339) |

### webservice.ErrorPageCheckRequest

| Campo | Tipo |
| --- | --- |
| `code` | integer |
| `file` | string |
| `html` | string |
| `source` | string |

### webservice.ErrorPageCheckResult

| Campo | Tipo |
| --- | --- |
| `preview` | string |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageOptions

| Campo | Tipo |
| --- | --- |
| `codes` | string |
| `intercept` | boolean |
| `page` | string |
| `style` | string |

### webservice.ErrorPageSaved

| Campo | Tipo |
| --- | --- |
| `page` | `webservice.ErrorPageView` |
| `report` | `webpage.CheckReport` |

### webservice.ErrorPageStyle

| Campo | Tipo |
| --- | --- |
| `page` | string |
| `style` | string |

### webservice.ErrorPageView

| Campo | Tipo |
| --- | --- |
| `error` | string |
| `file` | string |
| `key` | string |
| `name` | string |
| `remark` | string |
| `size` | integer |
| `source` | string |
| `updatedAt` | Hora (RFC 3339) |
| `usedBy` | Array de string |

### webservice.ErrorStylePreview

| Campo | Tipo |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.ForwardAuth

| Campo | Tipo |
| --- | --- |
| `copyHeaders` | Array de string |
| `loginFromLocation` | boolean |
| `loginUrl` | string |
| `url` | string |

### webservice.HeaderCheckRule

| Campo | Tipo |
| --- | --- |
| `exemptMethods` | Array de string |
| `exemptPaths` | Array de string |
| `methods` | Array de string |
| `path` | string |
| `requiredHeaders` | Array de string |

### webservice.HealthCheck

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `fails` | integer |
| `interval` | integer |
| `mode` | string |
| `passes` | integer |
| `path` | string |
| `timeout` | integer |

### webservice.IPList

| Campo | Tipo |
| --- | --- |
| `count` | integer |
| `enable` | boolean |
| `key` | string |
| `name` | string |
| `proxy` | string |
| `refreshHours` | integer |
| `remark` | string |
| `updatedAt` | Hora (RFC 3339) |
| `url` | string |

### webservice.IdentityHeader

| Campo | Tipo |
| --- | --- |
| `field` | string |
| `header` | string |

### webservice.KnockGrant

| Campo | Tipo |
| --- | --- |
| `minutes` | integer |
| `probeV4` | string |
| `probeV6` | string |
| `rule` | string |
| `v6Prefix` | integer |

### webservice.Listener

| Campo | Tipo |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array de string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `sites` | Array de `webservice.Site` |
| `tls` | boolean |

### webservice.ListenerView

| Campo | Tipo |
| --- | --- |
| `acceptProxyProtocol` | boolean |
| `accessPort` | integer |
| `accessScheme` | string |
| `autoFirewall` | boolean |
| `countries` | Array de string |
| `countryMode` | string |
| `default` | `webservice.Site` |
| `ech` | `webservice.ECHSettings` |
| `enable` | boolean |
| `error` | string |
| `firewall` | string |
| `firewallFailed` | boolean |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `key` | string |
| `listenIp` | string |
| `minTls` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `remark` | string |
| `running` | boolean |
| `siteCerts` | Mapa de Array de `webservice.SiteCert` |
| `sites` | Array de `webservice.Site` |
| `stats` | Mapa de Mapa de integer |
| `tls` | boolean |
| `upstreams` | Mapa de Array de `webservice.UpstreamStatus` |

### webservice.Location

| Campo | Tipo |
| --- | --- |
| `action` | string |
| `cleanUrls` | boolean |
| `contentType` | string |
| `deny` | string |
| `keepPath` | boolean |
| `listDir` | boolean |
| `notFoundPage` | string |
| `panel` | string |
| `prefix` | string |
| `redirectCode` | integer |
| `redirectTo` | string |
| `requestHeaders` | Array de string |
| `root` | string |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `stripPrefix` | boolean |
| `targets` | Array de string |
| `text` | string |
| `upstreamH2c` | boolean |

### webservice.LoginPage

| Campo | Tipo |
| --- | --- |
| `background` | string |
| `bgDim` | integer |
| `color` | string |
| `css` | string |
| `hideBrand` | boolean |
| `logo` | string |
| `style` | string |
| `subtitle` | string |
| `title` | string |

### webservice.LoginPageView

| Campo | Tipo |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `siteStyles` | Mapa de integer |
| `styles` | Array de string |

### webservice.LoginPreviewRequest

| Campo | Tipo |
| --- | --- |
| `loginPage` | `webservice.LoginPage` |
| `state` | string |
| `styles` | Array de string |

### webservice.LoginStylePreview

| Campo | Tipo |
| --- | --- |
| `html` | string |
| `id` | string |

### webservice.Maintenance

| Campo | Tipo |
| --- | --- |
| `backends` | Array de string |
| `days` | Array de integer |
| `duration` | integer |
| `enable` | boolean |
| `end` | string |
| `force` | boolean |
| `key` | string |
| `kind` | string |
| `name` | string |
| `remark` | string |
| `sites` | Array de string |
| `start` | string |

### webservice.OIDCClient

| Campo | Tipo |
| --- | --- |
| `allow` | Array de string |
| `id` | string |
| `name` | string |
| `public` | boolean |
| `redirectUris` | Array de string |
| `remark` | string |
| `secret` | string |

### webservice.OIDCSettings

| Campo | Tipo |
| --- | --- |
| `clients` | Array de `webservice.OIDCClient` |
| `enable` | boolean |
| `issuer` | string |
| `signingKey` | string |

### webservice.Panel

| Campo | Tipo |
| --- | --- |
| `altBadge` | boolean |
| `altClick` | string |
| `authGroups` | Array de string |
| `background` | string |
| `bgBlur` | integer |
| `bgDim` | integer |
| `cardStyle` | string |
| `columns` | integer |
| `defaultEngine` | integer |
| `description` | string |
| `enable` | boolean |
| `engines` | Array de `webservice.PanelEngine` |
| `favicon` | string |
| `foldNet` | boolean |
| `footer` | string |
| `footerUrl` | string |
| `gap` | integer |
| `group` | string |
| `groupCount` | boolean |
| `hideAppName` | boolean |
| `hideBrand` | boolean |
| `hideFooter` | boolean |
| `hideGo` | boolean |
| `hideLock` | boolean |
| `hideSkin` | boolean |
| `homeIcon` | string |
| `icon` | string |
| `iconSize` | integer |
| `key` | string |
| `lanCidrs` | Array de string |
| `links` | Array de `webservice.PanelLink` |
| `maxWidth` | integer |
| `mobileColumns` | integer |
| `name` | string |
| `remark` | string |
| `showLang` | boolean |
| `skin` | string |
| `subtitle` | string |
| `tabTitle` | string |
| `theme` | string |
| `title` | string |

### webservice.PanelAlt

| Campo | Tipo |
| --- | --- |
| `name` | string |
| `url` | string |

### webservice.PanelEngine

| Campo | Tipo |
| --- | --- |
| `authOnly` | boolean |
| `name` | string |
| `url` | string |

### webservice.PanelFaviconRequest

| Campo | Tipo |
| --- | --- |
| `urls` | Array de string |

### webservice.PanelFaviconResult

| Campo | Tipo |
| --- | --- |
| `from` | string |
| `icon` | string |
| `source` | string |

### webservice.PanelIconView

| Campo | Tipo |
| --- | --- |
| `cat` | string |
| `color` | string |
| `id` | string |
| `name` | string |
| `src` | string |
| `srcDark` | string |

### webservice.PanelLink

| Campo | Tipo |
| --- | --- |
| `alts` | Array de `webservice.PanelAlt` |
| `authOnly` | boolean |
| `color` | string |
| `description` | string |
| `group` | string |
| `hide` | boolean |
| `hideDesc` | boolean |
| `hideName` | boolean |
| `icon` | string |
| `lanUrl` | string |
| `mdns` | boolean |
| `name` | string |
| `sameTab` | boolean |
| `size` | string |
| `url` | string |

### webservice.PanelPreview

| Campo | Tipo |
| --- | --- |
| `html` | string |

### webservice.PanelPreviewRequest

| Campo | Tipo |
| --- | --- |
| `lan` | boolean |
| `panel` | `webservice.Panel` |

### webservice.PathRule

| Campo | Tipo |
| --- | --- |
| `auth` | string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `prefix` | string |

### webservice.Point

| Campo | Tipo |
| --- | --- |
| `bytes` | integer |
| `p50` | number |
| `p95` | number |
| `requests` | integer |
| `s4xx` | integer |
| `s5xx` | integer |
| `t` | integer |

### webservice.PreFilter

| Campo | Tipo |
| --- | --- |
| `action` | string |
| `denyPaths` | Array de string |
| `denySubstrings` | Array de string |
| `denyUserAgents` | Array de string |
| `enable` | boolean |
| `headerRules` | Array de `webservice.HeaderCheckRule` |

### webservice.Rate

| Campo | Tipo |
| --- | --- |
| `bps` | number |
| `qps` | number |
| `qps60` | number |
| `upBps` | number |

### webservice.RateLimit

| Campo | Tipo |
| --- | --- |
| `burst` | integer |
| `enable` | boolean |
| `maxConns` | integer |
| `rate` | number |
| `rules` | Array de `webservice.RateLimitRule` |
| `rulesOff` | boolean |
| `siteOff` | boolean |

### webservice.RateLimitRule

| Campo | Tipo |
| --- | --- |
| `burst` | integer |
| `keyBy` | string |
| `maxConns` | integer |
| `methods` | Array de string |
| `path` | string |
| `rate` | number |

### webservice.RatePoint

| Campo | Tipo |
| --- | --- |
| `bytes` | integer |
| `requests` | integer |
| `t` | integer |
| `up` | integer |

### webservice.ReplayBucket

| Campo | Tipo |
| --- | --- |
| `active` | integer |
| `bps` | number |
| `ips` | integer |
| `issue` | boolean |
| `qps` | number |
| `t` | integer |

### webservice.ReplayIndex

| Campo | Tipo |
| --- | --- |
| `bucket` | integer |
| `buckets` | Array de `webservice.ReplayBucket` |
| `end` | integer |
| `frames` | integer |
| `from` | integer |
| `limit` | integer |
| `samples` | integer |
| `settings` | `webservice.ReplaySettings` |
| `start` | integer |
| `step` | integer |
| `to` | integer |
| `used` | integer |

### webservice.ReplayMeta

| Campo | Tipo |
| --- | --- |
| `end` | integer |
| `frameEnd` | integer |
| `frameStart` | integer |
| `next` | integer |
| `prev` | integer |
| `start` | integer |
| `step` | integer |

### webservice.ReplaySettings

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `sizeMB` | integer |

### webservice.Rewrite

| Campo | Tipo |
| --- | --- |
| `code` | integer |
| `pattern` | string |
| `redirect` | boolean |
| `to` | string |

### webservice.RouteMatchListener

| Campo | Tipo |
| --- | --- |
| `cert` | `webservice.SiteCert` |
| `entry` | string |
| `error` | string |
| `listener` | string |
| `listenerName` | string |
| `location` | string |
| `outcome` | string |
| `port` | integer |
| `redirectTo` | string |
| `rule` | string |
| `running` | boolean |
| `site` | `webservice.RouteMatchSite` |
| `status` | integer |
| `steps` | Array de `webservice.RouteMatchStep` |

### webservice.RouteMatchResult

| Campo | Tipo |
| --- | --- |
| `candidates` | Array de `webservice.RouteMatchListener` |
| `clientIp` | string |
| `host` | string |
| `method` | string |
| `path` | string |
| `port` | integer |
| `revision` | string |
| `scheme` | string |
| `url` | string |

### webservice.RouteMatchSite

| Campo | Tipo |
| --- | --- |
| `default` | boolean |
| `domain` | string |
| `key` | string |
| `matchKind` | string |
| `name` | string |
| `type` | string |

### webservice.RouteMatchStep

| Campo | Tipo |
| --- | --- |
| `code` | string |
| `params` | Mapa de string |
| `runtime` | boolean |
| `verdict` | string |

### webservice.Settings

| Campo | Tipo |
| --- | --- |
| `authMarkerKey` | string |
| `authSecret` | string |
| `authUsers` | Array de `webservice.AuthUser` |
| `autoBanSeconds` | integer |
| `enable` | boolean |
| `lanCidrs` | Array de string |
| `logRequestHeaders` | Array de string |
| `oauthCallbackBase` | string |
| `oauthProviders` | Array de `thirdauth.Provider` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `realIPFrom` | Array de string |
| `realIPHeaders` | Array de string |
| `realPortHeader` | string |
| `selfServicePassword` | boolean |
| `ssoDomain` | string |
| `ssoDomains` | Array de string |
| `trustedProxies` | Array de string |

### webservice.ShareLink

| Campo | Tipo |
| --- | --- |
| `expiresAt` | Hora (RFC 3339) |
| `key` | string |
| `maxUses` | integer |
| `name` | string |
| `pathPrefix` | string |
| `token` | string |

### webservice.Site

| Campo | Tipo |
| --- | --- |
| `accessLog` | boolean |
| `adminPass` | boolean |
| `asnMode` | string |
| `asns` | Array de integer |
| `authOptional` | boolean |
| `basicAuth` | boolean |
| `cache` | `webservice.CacheConfig` |
| `cleanUrls` | boolean |
| `clientTimeouts` | `webservice.ClientTimeouts` |
| `compress` | boolean |
| `contentType` | string |
| `cors` | boolean |
| `countries` | Array de string |
| `countryMode` | string |
| `denyClose` | boolean |
| `disableKeepAlives` | boolean |
| `domains` | Array de string |
| `enable` | boolean |
| `errorPage` | `webservice.ErrorPageOptions` |
| `favicon` | string |
| `forwardAdminCookies` | boolean |
| `forwardAuth` | `webservice.ForwardAuth` |
| `forwardedHeaders` | boolean |
| `group` | string |
| `health` | `webservice.HealthCheck` |
| `identityHeaders` | Array de `webservice.IdentityHeader` |
| `insecureSkipVerify` | boolean |
| `ipDenyList` | Array de string |
| `ipDenySets` | Array de string |
| `ipList` | Array de string |
| `ipMode` | string |
| `ipSets` | Array de string |
| `keepPath` | boolean |
| `key` | string |
| `knock` | string |
| `knockGrant` | `webservice.KnockGrant` |
| `knockLan` | boolean |
| `knockLanCidrs` | Array de string |
| `lbPolicy` | string |
| `listDir` | boolean |
| `locations` | Array de `webservice.Location` |
| `loginStyle` | string |
| `name` | string |
| `notFoundPage` | string |
| `oauthUsers` | Array de string |
| `panel` | string |
| `passAuthCookies` | boolean |
| `preFilter` | `webservice.PreFilter` |
| `rateLimit` | `webservice.RateLimit` |
| `redirectCode` | integer |
| `redirectTo` | string |
| `remark` | string |
| `requestHeaders` | Array de string |
| `responseHeaders` | Array de string |
| `rewrites` | Array de `webservice.Rewrite` |
| `robots` | string |
| `robotsText` | string |
| `root` | string |
| `rules` | Array de `webservice.PathRule` |
| `sendProxyProtocol` | boolean |
| `shareLinks` | Array de `webservice.ShareLink` |
| `sharedUsers` | boolean |
| `spaFallback` | boolean |
| `statusCode` | integer |
| `targets` | Array de string |
| `text` | string |
| `timeouts` | `webservice.BackendTimeouts` |
| `trustAuthUsers` | boolean |
| `trustBackendAuth` | boolean |
| `type` | string |
| `upstreamH2c` | boolean |
| `upstreamProxy` | string |
| `upstreamSniFromHost` | boolean |
| `useTargetHost` | boolean |
| `userHeader` | string |
| `userRoutes` | Array de `webservice.UserRoute` |
| `users` | Array de string |
| `waf` | string |
| `webAuth` | boolean |

### webservice.SiteBatchCountry

| Campo | Tipo |
| --- | --- |
| `countries` | Array de string |
| `mode` | string |

### webservice.SiteBatchOptions

| Campo | Tipo |
| --- | --- |
| `accessLog` | boolean |
| `compress` | boolean |
| `cors` | boolean |
| `country` | `webservice.SiteBatchCountry` |
| `denyClose` | boolean |
| `errorPage` | `webservice.ErrorPageStyle` |
| `forwardedHeaders` | boolean |
| `waf` | string |

### webservice.SiteBatchRequest

| Campo | Tipo |
| --- | --- |
| `action` | string |
| `domains` | Array de string |
| `from` | string |
| `move` | `webservice.SiteMoveTarget` |
| `options` | `webservice.SiteBatchOptions` |
| `sites` | Array de `webservice.SiteRef` |
| `to` | string |

### webservice.SiteBatchResult

| Campo | Tipo |
| --- | --- |
| `changed` | integer |
| `moved` | Array de `webservice.SiteMoved` |
| `unchanged` | integer |

### webservice.SiteCert

| Campo | Tipo |
| --- | --- |
| `domain` | string |
| `name` | string |
| `notAfter` | Hora (RFC 3339) |

### webservice.SiteMoveTarget

| Campo | Tipo |
| --- | --- |
| `after` | string |
| `before` | string |
| `group` | string |
| `listener` | string |

### webservice.SiteMoved

| Campo | Tipo |
| --- | --- |
| `from` | `webservice.SiteRef` |
| `to` | `webservice.SiteRef` |

### webservice.SiteRef

| Campo | Tipo |
| --- | --- |
| `listener` | string |
| `site` | string |

### webservice.SiteSharedUsers

| Campo | Tipo |
| --- | --- |
| `disableAuth` | boolean |
| `listener` | string |
| `sharedUsers` | boolean |
| `site` | string |

### webservice.SiteStatsView

| Campo | Tipo |
| --- | --- |
| `blocked` | Mapa de integer |
| `bytesOut` | integer |
| `series` | Array de `webservice.Point` |
| `status` | Mapa de integer |
| `topCountries` | Array de `webservice.TopItem` |
| `topIps` | Array de `webservice.TopItem` |
| `upstreams` | Array de `webservice.UpstreamStatus` |

### webservice.SiteTemplateView

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `listener` | string |
| `listenerName` | string |
| `name` | string |
| `omitted` | Array de string |
| `site` | Mapa de Qualquer |

### webservice.SunPanelIconStats

| Campo | Tipo |
| --- | --- |
| `builtin` | integer |
| `fallback` | integer |
| `iconify` | integer |
| `inline` | integer |
| `remote` | integer |
| `text` | integer |

### webservice.SunPanelImportResult

| Campo | Tipo |
| --- | --- |
| `appVersion` | string |
| `format` | string |
| `groups` | integer |
| `icons` | `webservice.SunPanelIconStats` |
| `links` | Array de `webservice.PanelLink` |
| `notes` | Array de `webservice.SunPanelNote` |
| `total` | integer |

### webservice.SunPanelNote

| Campo | Tipo |
| --- | --- |
| `group` | string |
| `kind` | string |
| `name` | string |
| `value` | string |

### webservice.TopItem

| Campo | Tipo |
| --- | --- |
| `count` | integer |
| `key` | string |

### webservice.TopoAction

| Campo | Tipo |
| --- | --- |
| `id` | string |
| `kind` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |

### webservice.TopoIP

| Campo | Tipo |
| --- | --- |
| `active` | integer |
| `activeAt` | Mapa de integer |
| `ip` | string |
| `last` | integer |
| `nodes` | Array de string |

### webservice.TopoListener

| Campo | Tipo |
| --- | --- |
| `actions` | Array de `webservice.TopoAction` |
| `active` | integer |
| `enable` | boolean |
| `error` | string |
| `http3` | boolean |
| `httpPort` | integer |
| `httpPortMode` | string |
| `id` | string |
| `key` | string |
| `listenIp` | string |
| `name` | string |
| `network` | string |
| `plainHttp` | string |
| `port` | integer |
| `proxyProtocol` | boolean |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `sites` | Array de `webservice.TopoSite` |
| `tls` | boolean |

### webservice.TopoPath

| Campo | Tipo |
| --- | --- |
| `active` | integer |
| `bytes` | integer |
| `id` | string |
| `kind` | string |
| `prefix` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `target` | string |

### webservice.TopoSite

| Campo | Tipo |
| --- | --- |
| `accessLog` | boolean |
| `active` | integer |
| `blocked` | Mapa de integer |
| `closed` | integer |
| `default` | boolean |
| `domains` | Array de string |
| `enable` | boolean |
| `errors` | integer |
| `group` | string |
| `guards` | Array de string |
| `id` | string |
| `key` | string |
| `name` | string |
| `paths` | Array de `webservice.TopoPath` |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `running` | boolean |
| `status` | Mapa de integer |
| `target` | string |
| `type` | string |
| `upstreams` | Array de `webservice.TopoUpstream` |

### webservice.TopoUpstream

| Campo | Tipo |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `id` | string |
| `match` | string |
| `rate` | `webservice.Rate` |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.TopologyView

| Campo | Tipo |
| --- | --- |
| `active` | integer |
| `enabled` | boolean |
| `focus` | string |
| `ipTotal` | integer |
| `ipTruncated` | boolean |
| `ips` | Array de `webservice.TopoIP` |
| `listeners` | Array de `webservice.TopoListener` |
| `rate` | `webservice.Rate` |
| `replay` | `webservice.ReplayMeta` |
| `requests` | integer |
| `series` | Array de `webservice.RatePoint` |
| `seriesStep` | integer |
| `time` | integer |
| `window` | integer |

### webservice.UpstreamStatus

| Campo | Tipo |
| --- | --- |
| `backup` | boolean |
| `bytes` | integer |
| `conns` | integer |
| `healthy` | boolean |
| `match` | string |
| `requests` | integer |
| `scope` | string |
| `url` | string |
| `weight` | integer |

### webservice.UserRoute

| Campo | Tipo |
| --- | --- |
| `targets` | Array de string |
| `users` | Array de string |

### webservice.UserSite

| Campo | Tipo |
| --- | --- |
| `basicAuth` | boolean |
| `default` | boolean |
| `domains` | Array de string |
| `enable` | boolean |
| `forwardAuth` | boolean |
| `group` | string |
| `listener` | string |
| `listenerEnable` | boolean |
| `listenerName` | string |
| `name` | string |
| `otherAuth` | boolean |
| `port` | integer |
| `sharedUsers` | boolean |
| `site` | string |
| `tls` | boolean |
| `type` | string |
| `webAuth` | boolean |

### webservice.UsersRequest

| Campo | Tipo |
| --- | --- |
| `authUsers` | Array de `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array de `webservice.SiteSharedUsers` |
| `ssoDomain` | string |
| `ssoDomains` | Array de string |

### webservice.UsersView

| Campo | Tipo |
| --- | --- |
| `authUsers` | Array de `webservice.AuthUser` |
| `oidc` | `webservice.OIDCSettings` |
| `passkeyLogin` | boolean |
| `passkeyOnly` | boolean |
| `selfServicePassword` | boolean |
| `sites` | Array de `webservice.UserSite` |
| `ssoDomains` | Array de string |

### webservice.asnSearchResult

| Campo | Tipo |
| --- | --- |
| `items` | Array de `geoip.ASNResult` |
| `loaded` | boolean |
| `total` | integer |

### webservice.banRequest

| Campo | Tipo |
| --- | --- |
| `key` | string |
| `seconds` | integer |

### webservice.cachePurgeRequest

| Campo | Tipo |
| --- | --- |
| `listener` | string |
| `path` | string |
| `site` | string |

### webservice.cachePurgeResult

| Campo | Tipo |
| --- | --- |
| `bytes` | integer |
| `enabled` | boolean |
| `entries` | integer |
| `maxBytes` | integer |
| `removed` | integer |

### webservice.closeConnRequest

| Campo | Tipo |
| --- | --- |
| `banSeconds` | integer |
| `id` | string |
| `listener` | string |
| `site` | string |

### webservice.closeConnResult

| Campo | Tipo |
| --- | --- |
| `banKey` | string |
| `closed` | integer |

### webservice.diagnoseRequest

| Campo | Tipo |
| --- | --- |
| `domain` | string |
| `listener` | string |
| `publicIps` | Array de string |
| `site` | string |

### webservice.geoipDownload

| Campo | Tipo |
| --- | --- |
| `proxy` | string |
| `url` | string |

### webservice.totpRequest

| Campo | Tipo |
| --- | --- |
| `name` | string |

### webservice.totpResponse

| Campo | Tipo |
| --- | --- |
| `secret` | string |
| `url` | string |

### webterminal.Connection

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `local` | `webterminal.LocalConfig` |
| `name` | string |
| `quickAccessDirs` | Array de string |
| `remark` | string |
| `ssh` | `webterminal.SSHConfig` |
| `telnet` | `webterminal.TelnetConfig` |
| `type` | string |

### webterminal.Credential

| Campo | Tipo |
| --- | --- |
| `authType` | string |
| `enable` | boolean |
| `key` | string |
| `keyFile` | string |
| `name` | string |
| `passphrase` | string |
| `password` | string |
| `privateKey` | string |
| `remark` | string |
| `username` | string |

### webterminal.LocalConfig

| Campo | Tipo |
| --- | --- |
| `env` | Mapa de string |
| `shell` | string |
| `workDir` | string |

### webterminal.Proxy

| Campo | Tipo |
| --- | --- |
| `enabled` | boolean |
| `host` | string |
| `password` | string |
| `port` | integer |
| `type` | string |
| `username` | string |

### webterminal.SSHConfig

| Campo | Tipo |
| --- | --- |
| `authType` | string |
| `credentialKey` | string |
| `host` | string |
| `hostKey` | string |
| `hostKeyType` | string |
| `keepAlive` | integer |
| `keyFile` | string |
| `passphrase` | string |
| `password` | string |
| `port` | integer |
| `privateKey` | string |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |
| `workDir` | string |

### webterminal.TelnetConfig

| Campo | Tipo |
| --- | --- |
| `host` | string |
| `password` | string |
| `port` | integer |
| `proxy` | `webterminal.Proxy` |
| `timeout` | integer |
| `username` | string |

### wireguard.Instance

| Campo | Tipo |
| --- | --- |
| `addresses` | string |
| `autoFirewall` | boolean |
| `driver` | string |
| `enable` | boolean |
| `forward` | boolean |
| `group` | string |
| `ifName` | string |
| `key` | string |
| `listenPort` | integer |
| `masquerade` | boolean |
| `mtu` | integer |
| `name` | string |
| `peers` | Array de `wireguard.Peer` |
| `privateKey` | string |
| `publicEndpoint` | string |
| `remark` | string |

### wireguard.KeyPair

| Campo | Tipo |
| --- | --- |
| `privateKey` | string |
| `publicKey` | string |

### wireguard.Peer

| Campo | Tipo |
| --- | --- |
| `allowedIPs` | string |
| `clientAllowedIPs` | string |
| `clientDNS` | string |
| `enable` | boolean |
| `endpoint` | string |
| `keepalive` | integer |
| `name` | string |
| `presharedKey` | string |
| `privateKey` | string |
| `publicKey` | string |
| `remark` | string |

### wireguard.PeerConfigView

| Campo | Tipo |
| --- | --- |
| `config` | string |
| `name` | string |

### wireguard.PeerStatus

| Campo | Tipo |
| --- | --- |
| `endpoint` | string |
| `lastHandshake` | Hora (RFC 3339) |
| `name` | string |
| `online` | boolean |
| `publicKey` | string |
| `rx` | integer |
| `tx` | integer |

### wireguard.StatusView

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `error` | string |
| `iface` | string |
| `key` | string |
| `kind` | string |
| `listenPort` | integer |
| `name` | string |
| `notes` | Array de string |
| `online` | integer |
| `peers` | Array de `wireguard.PeerStatus` |
| `publicKey` | string |
| `status` | string |

### wol.AgentInfo

| Campo | Tipo |
| --- | --- |
| `addr` | string |
| `host` | string |
| `lastSeen` | integer |
| `online` | boolean |
| `os` | string |
| `since` | integer |
| `version` | string |

### wol.BemfaSettings

| Campo | Tipo |
| --- | --- |
| `enable` | boolean |
| `uid` | string |

### wol.BemfaStatus

| Campo | Tipo |
| --- | --- |
| `connected` | boolean |
| `error` | string |
| `since` | integer |
| `topics` | integer |

### wol.Device

| Campo | Tipo |
| --- | --- |
| `agentToken` | string |
| `bemfaTopic` | string |
| `broadcastIps` | Array de string |
| `checkAddr` | string |
| `checkMode` | string |
| `enable` | boolean |
| `group` | string |
| `key` | string |
| `macs` | Array de string |
| `name` | string |
| `port` | integer |
| `remark` | string |
| `repeat` | integer |
| `shutdownCommand` | string |
| `shutdownConn` | string |
| `shutdownHttp` | `wol.HTTPAction` |
| `shutdownMode` | string |

### wol.HTTPAction

| Campo | Tipo |
| --- | --- |
| `body` | string |
| `headers` | Array de string |
| `insecure` | boolean |
| `method` | string |
| `url` | string |

### wol.SSHTarget

| Campo | Tipo |
| --- | --- |
| `host` | string |
| `key` | string |
| `name` | string |
| `trusted` | boolean |

### wol.bemfaView

| Campo | Tipo |
| --- | --- |
| `settings` | `wol.BemfaSettings` |
| `status` | `wol.BemfaStatus` |

### wol.powerRequest

| Campo | Tipo |
| --- | --- |
| `action` | string |

### wol.shutdownResult

| Campo | Tipo |
| --- | --- |
| `output` | string |

