# Alta disponibilidade

O Gately não tem recurso de cluster embutido. Para evitar um ponto único de falha, é possível executar dois Gately em modo primário/secundário com o [keepalived](https://www.keepalived.org/): o keepalived move um IP virtual (VIP) entre as duas máquinas, o redirecionamento de portas do roteador ou o DNS aponta para esse VIP e, se o nó primário falhar, o VIP passa para o secundário em poucos segundos. Em vez do keepalived, também é possível usar um balanceador de carga já existente (HAProxy, balanceador de um provedor de nuvem etc.).

A solução tem três partes:

1. **Verificação de integridade**: `/api/health` informa ao keepalived ou ao balanceador se esta máquina pode continuar atendendo;
2. **Sincronização da configuração**: o nó primário copia periodicamente a configuração compartilhada (sites, redirecionamento de portas etc.) para o secundário, que a aplica na reinicialização por meio da [configuração declarativa](/pt-BR/docs/guide/configuration#apply);
3. **Certificados**: o nó secundário [obtém os certificados](/pt-BR/docs/modules/ssl#url) do primário; somente o primário emite e renova.

## Verificação de integridade {#health}

`GET /api/health` não exige login. Com a máquina saudável, responde 200 e `{"status":"ok"}`; caso contrário, responde 503 e `{"status":"unavailable"}`, sem nenhuma outra informação na resposta.

- Por padrão são verificados o Serviço Web, o redirecionamento de portas e o roteamento de protocolos (módulos desativados são ignorados). Se algum módulo tiver falha ao iniciar uma escuta (porta em uso, certificado inválido etc.), a máquina é considerada indisponível, de acordo com o status vermelho da página de visão geral;
- `?modules=webservice,portforward` verifica apenas os módulos listados; se um módulo listado estiver desativado ou não existir, a máquina é considerada indisponível. Com `?modules=` vazio, só se verifica se o processo e a interface de administração respondem. Sem login, só é possível listar `webservice`, `portforward` e `protoroute`, e outros módulos retornam 400; com qualquer token de API válido ou uma sessão logada, qualquer módulo pode ser listado (por exemplo `?modules=webservice,frp`);
- A interface usa a porta de administração; banimentos, restrição à rede local e porta de administração oculta continuam valendo. Se houver uma ["Entrada segura"](/pt-BR/docs/guide/hardening), a requisição precisa trazer qualquer [token de API](/pt-BR/docs/reference/api) válido (`Authorization: Bearer gtl_xxxx`); o ideal é criar um token só para isso, marcando apenas a permissão de leitura de "Métricas (Prometheus)".

```bash
curl -fsS http://127.0.0.1:16680/api/health
```

No Docker Compose, pode ser usada como verificação de integridade do contêiner (a imagem inclui o curl):

```yaml
services:
  gately:
    healthcheck:
      test: ["CMD", "curl", "-fsS", "-o", "/dev/null", "http://127.0.0.1:16680/api/health"]
      interval: 30s
      timeout: 5s
      retries: 3
```

O Docker apenas marca o contêiner como unhealthy e não o reinicia; para reiniciar automaticamente, use uma ferramenta como o autoheal.

## Passo a passo

O exemplo usa duas máquinas na rede local: nó primário `192.168.1.11`, nó secundário `192.168.1.12`, VIP `192.168.1.10`, interface de rede `eth0` e porta de administração padrão 16680.

### 1. Instalar o Gately nas duas máquinas

Instale o Gately em cada máquina e conclua o primeiro login; a conta de administrador, os tokens de API e as configurações globais são independentes em cada uma. Em implantações com Docker, recomenda-se `network_mode: host`; no mínimo, mapeie as portas do plano de dados, como 80 e 443, para todos os endereços do host.

Deixe o endereço de escuta do Serviço Web vazio (todos os endereços) e não informe o VIP nem o IP de uma das máquinas: o nó secundário precisa conseguir escutar mesmo sem o VIP, senão a verificação de integridade ficará indisponível o tempo todo. Use como backend do site um endereço acessível pelas duas máquinas; `127.0.0.1` só funciona se o serviço de backend existir nas duas.

### 2. Sincronização da configuração

Altere a configuração compartilhada somente no nó primário. O script abaixo roda no primário, compara o conteúdo dos arquivos e, havendo mudanças, copia para o diretório de configuração declarativa do secundário e reinicia o Gately nele. O primário precisa conseguir entrar no secundário por SSH com chave, e as duas máquinas precisam ter o rsync instalado.

```bash
#!/bin/sh
# Executado no nó primário: sincroniza a configuração compartilhada com o nó secundário e reinicia o Gately nele quando o conteúdo mudou
set -eu
SRC_DIR=/etc/gately                     # Diretório de configuração do nó primário
PEER=root@192.168.1.12                  # Endereço SSH do nó secundário
APPLY_DIR=/etc/gately-shared            # Diretório de configuração declarativa do nó secundário
FILES="webservice.json portforward.json protoroute.json waf.json"
RESTART="systemctl restart gately"      # Em implantações com Docker: docker restart gately

cd "${SRC_DIR}"
set --
for f in ${FILES}; do
  if [ -f "${f}" ]; then
    set -- "$@" "${f}"
  fi
done
if [ "$#" -eq 0 ]; then
  exit 0
fi
# -c compara pelo conteúdo, -i só imprime quando há arquivos alterados
changed=$(rsync -ci --chmod=F600 "$@" "${PEER}:${APPLY_DIR}/")
if [ -n "${changed}" ]; then
  ssh "${PEER}" "${RESTART}"
fi
```

Crie antes esse diretório no nó secundário: `install -d -m 700 /etc/gately-shared`. Basta executar o script uma vez por minuto com cron ou um timer do systemd. O nó secundário inicia com `-apply /etc/gately-shared` (no Docker, defina a variável de ambiente `GATELY_APPLY_DIR` e monte o diretório); a cada inicialização, os arquivos desse diretório sobrescrevem os do diretório de configuração, e o conteúdo antigo fica salvo no histórico de configuração. `APPLY_DIR`, assim como o diretório de configuração, contém chaves, por isso mantenha a permissão 0700.

Arquivos sincronizados:

| Arquivo | Conteúdo |
| --- | --- |
| `webservice.json` | Listeners, sites, controle de acesso, usuários dos sites e painéis de navegação do Serviço Web; a chave de assinatura da autenticação web também está nele, de modo que o login dos visitantes nos sites do primário continua válido depois da troca para o secundário |
| `portforward.json` | Regras de redirecionamento de portas |
| `protoroute.json` | Regras de roteamento de protocolos |
| `waf.json` | Instâncias e regras do WAF |

Arquivos sincronizados conforme a necessidade: `guard.json` (regras de proteção contra intrusão), `knock.json` (port knocking), `fileusers.json` e a configuração dos serviços de arquivos. Os arquivos a seguir permanecem independentes em cada máquina e não devem ser sincronizados:

- `account.json`, `tokens.json`, `gately.json`: conta de administrador, tokens e configurações globais (incluindo a porta de administração); o `-apply` já se recusa a sobrescrever os dois primeiros;
- `ssl.json`: os certificados são emitidos pelo primário, e o secundário os obtém como no próximo passo;
- `ddns.json`, `stun.json`, `cron.json`, `backup.json`, `notify.json`: tarefas agendadas e ações externas seriam executadas em duplicidade se as duas máquinas as rodassem; configure-as somente no primário;
- Configurações de rede do Tailscale, NetBird, EasyTier, frp, cloudflared etc.: contêm a identidade do nó, e depois de copiadas as duas máquinas entrariam em conflito;
- Dados de execução: logs, auditoria de visitantes, lista de banimentos, estatísticas de tráfego, `fwopen-*.json` etc.

Alterações feitas nos arquivos sincronizados no nó secundário são sobrescritas na próxima sincronização; altere no primário e aguarde a sincronização.

### 3. Certificados

O primário emite e renova os certificados normalmente; recomenda-se a validação DNS-01, porque a HTTP-01 exige que o VIP esteja justamente no primário. No secundário, adicione para cada certificado um certificado com a origem "Obter de uma URL", usando os endereços do primário:

```text
http://192.168.1.11:16680/api/ssl/certs/<chave>/download?type=pem
http://192.168.1.11:16680/api/ssl/certs/<chave>/download?type=key
```

Nos cabeçalhos da requisição, informe `Authorization: Bearer <token de API no nó primário>`; o token precisa da permissão de escrita do módulo de certificados (o conteúdo baixado inclui a chave privada). O secundário baixa a cada 30 minutos e, com o primário offline, continua usando os certificados existentes. Os sites escolhem o certificado pelo domínio, então os identificadores dos certificados nas duas máquinas não precisam ser iguais. Se o nó primário tiver [HTTPS na administração](/pt-BR/docs/guide/hardening) ativado, use o endereço `https://`; o download contém a chave privada, então use sempre HTTPS quando as duas máquinas não estiverem em uma rede local confiável.

### 4. keepalived

Instale o keepalived nas duas máquinas (Debian/Ubuntu: `apt install keepalived`). O `/etc/keepalived/keepalived.conf` do nó primário:

```text
global_defs {
    script_user root
    enable_script_security
}

vrrp_script chk_gately {
    script "/usr/bin/curl -fsS -o /dev/null --max-time 2 http://127.0.0.1:16680/api/health"
    interval 2
    fall 2
    rise 2
}

vrrp_instance gately {
    state MASTER
    interface eth0
    virtual_router_id 51
    priority 150
    advert_int 1
    authentication {
        auth_type PASS
        auth_pass change-me
    }
    virtual_ipaddress {
        192.168.1.10/24
    }
    track_script {
        chk_gately
    }
}
```

No secundário o arquivo é igual, com `state` alterado para `BACKUP` e `priority` para `100`. Se houver uma "Entrada segura", acrescente `-H 'Authorization: Bearer gtl_xxxx'` ao comando curl. Sem o token, a verificação de saúde retorna 404 o tempo todo, e esse nó fica em FAULT sem nunca assumir o VIP.

Depois de 2 falhas seguidas na verificação (cerca de 4 segundos), o primário entra no estado FAULT e libera o VIP, e o secundário assume; quando o primário se recupera, o VIP volta automaticamente. Por fim, aponte o redirecionamento de portas do roteador, o DNS interno ou o registro DDNS para o VIP `192.168.1.10`.

### Usar um balanceador de carga

Com um balanceador já existente, como o HAProxy, o keepalived não é necessário: use os dois Gately como backends e avalie a disponibilidade pela interface de verificação de integridade. Exemplo com HTTPS terminado no Gately:

```text
backend gately_https
    mode tcp
    option httpchk GET /api/health
    http-check expect status 200
    server gately1 192.168.1.11:443 check port 16680 send-proxy-v2
    server gately2 192.168.1.12:443 check port 16680 send-proxy-v2 backup
```

`send-proxy-v2` repassa o IP real do visitante; para isso, ative "Aceitar protocolo PROXY" no listener do Gately e adicione o balanceador a "Origens PROXY confiáveis". Sem `backup`, as duas máquinas recebem tráfego ao mesmo tempo; nesse caso, contadores de falhas de login, banimentos, contadores do WAF e outros estados não são compartilhados entre elas, e convém fixar as requisições do mesmo visitante em uma máquina com afinidade de sessão.

## Efeitos da troca

- As conexões já estabelecidas (downloads, WebSocket, redirecionamento TCP) são encerradas, e o cliente chega ao novo nó ao reconectar;
- O login da autenticação web dos sites continua válido; o login na interface de administração é independente em cada máquina, então administre cada uma pelo seu próprio endereço;
- Enquanto o secundário assume, recursos configurados só no primário, como DDNS, emissão de certificados, tarefas agendadas e notificações, não são executados; quando o primário se recupera, continuam normalmente;
- Senhas que usuários compartilhados alteram sozinhos no secundário e Passkeys registradas nele ficam gravadas localmente no secundário e são sobrescritas na primeira sincronização após a recuperação do primário;
- A auditoria de visitantes, os logs e as estatísticas de tráfego são registrados em cada máquina separadamente.
