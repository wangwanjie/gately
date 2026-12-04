# Roteamento por protocolo

Vários serviços compartilham uma única porta pública (por exemplo, um site, uma VPN, SSH e Área de Trabalho Remota, todos na 443). O Gately lê os primeiros dados enviados pelo cliente para identificar o protocolo, depois examina o domínio (SNI) e o ALPN do handshake TLS ou o Host do HTTP, e repassa a conexão inteira ao backend correspondente. Nada é descriptografado nem terminado aqui, então os certificados TLS continuam nos backends. Ele faz o trabalho das regras `req_ssl_sni` do haproxy somado ao sslh.

O roteamento por domínio (roteamento SNI) é um caso particular: adicione uma rota TLS e preencha os domínios.

Cada regra tem:

- Escuta: o protocolo (somente TCP; tcp é pilha dupla, tcp4 / tcp6 usam uma única família de endereços), o endereço e as portas de escuta (`443`, `443,8443` ou um intervalo);
- Rotas: cada rota tem um protocolo, um nome, endereços de destino (vários endereços são tentados em sequência, com failover), uma porta de destino opcional (vazia significa a porta de escuta) e uma configuração do protocolo PROXY (desativado, v1 ou v2). A configuração PROXY pertence à rota porque alguns backends a exigem e outros a recusam;
- Um destino padrão: os endereços de destino, as portas de destino e a configuração do protocolo PROXY da própria regra, usado quando nenhuma rota corresponde ou o protocolo não é reconhecido;
- Um tempo de detecção: quantos segundos esperar por dados reconhecíveis do cliente; 0 usa o padrão de 5 segundos.

Cada porta também limita as conexões simultâneas de uma única origem (um endereço IPv4 ou um /64 IPv6), por padrão a metade do máximo de conexões; defina «Máximo de conexões por origem» na regra ou altere o padrão nas configurações globais. Endereços de loopback e privados não são limitados; conexões que não enviam dados ficam a cargo do tempo de detecção. Se um relay público ou proxy de entrada faz todos os visitantes aparecerem como a mesma origem, adicione o endereço dele (IP ou CIDR) a "Origens sem limite por origem" nas configurações globais.

## Protocolos reconhecidos

| Protocolo da rota | Reconhecido por | Correspondência adicional |
| --- | --- | --- |
| TLS | O registro de handshake TLS (ClientHello) | Domínio (SNI), ALPN |
| HTTP | O método e a versão `HTTP/` na linha de requisição, incluindo CONNECT, métodos WebDAV e HTTP/2 com conhecimento prévio (h2c) | Domínio (cabeçalho Host) |
| SSH | A string de versão do cliente `SSH-` | — |
| RDP (Área de Trabalho Remota) | O cabeçalho TPKT e a solicitação de conexão X.224 | — |
| SOCKS4 / SOCKS5 | Requisições SOCKS4 e SOCKS4a e a negociação de método do SOCKS5 | — |
| OpenVPN (TCP) | O pacote de hard reset do cliente, incluindo tls-auth, tls-crypt e tls-crypt-v2 | — |
| XMPP | Uma declaração XML ou `<stream:stream` | — |
| MQTT | O pacote CONNECT (3.1, 3.1.1, 5.0) | — |
| PostgreSQL | A mensagem de inicialização, SSLRequest e GSSENCRequest | — |
| Minecraft (Java Edition) | O pacote de handshake; o ping da lista de servidores da 1.6 e anteriores | Endereço do servidor |
| RTSP | A versão `RTSP/1.0` ou `RTSP/2.0` na linha de requisição (câmeras IP, NVRs) | — |
| SIP | A versão `SIP/2.0` na linha de requisição (TCP) | — |
| Redis | Comandos enviados como arrays RESP | — |
| AMQP | O cabeçalho de protocolo `AMQP` (0-9-1 e 1.0, RabbitMQ e outros) | — |
| SMB | Requisições de negociação SMB1, SMB2 e SMB3 dentro de uma mensagem de sessão NetBIOS | — |
| Git | A primeira pkt-line do protocolo `git://` (git daemon) | — |
| IRC | O comando CAP, PASS, NICK ou USER que o cliente envia primeiro | — |
| ADB | A mensagem CNXN do Android Debug Bridge (adb connect) | — |
| BitTorrent | Um handshake entre pares sem criptografia | — |
| Tempo de espera | O cliente não envia nada dentro do tempo de detecção | — |

## Correspondência

Rotas TLS, HTTP e Minecraft correspondem por domínio (o Minecraft usa o endereço do servidor digitado pelo cliente, lido do handshake; os dados acrescentados por Forge, BungeeCord ou TCPShield são ignorados): primeiro os domínios exatos (`vpn.example.com`), depois o curinga mais longo (`*.example.com`, em qualquer profundidade), depois `*` (qualquer conexão que traga um domínio) e, por fim, as rotas sem domínio (todas as conexões daquele protocolo, incluindo as sem SNI ou Host). Os domínios não diferenciam maiúsculas de minúsculas. Ao salvar, os domínios ficam em minúsculas e os internacionalizados são convertidos para punycode; valores com porta, caminho ou `@` são recusados.

Rotas TLS também podem listar valores ALPN: a rota só corresponde quando o cliente oferece um deles. No mesmo domínio, rotas com ALPN têm prioridade e, quando o ALPN não corresponde, a busca segue para domínios mais amplos. Por exemplo, envie `acme-tls/1` ao programa que responde à validação de certificado TLS-ALPN-01, ou `postgresql` às conexões TLS diretas do PostgreSQL 17. Dentro de um protocolo, um domínio (com um dado ALPN) só pode pertencer a uma rota; os demais protocolos admitem uma rota cada.

"Tempo de espera" serve para protocolos em que o servidor envia primeiro, como VNC, MySQL, FTP, SMTP, POP3 e IMAP: seus clientes conectam e aguardam o servidor, então o Gately não recebe nada e não consegue distinguir qual é. Por isso cada porta pode enviar apenas um deles para a rota Tempo de espera, e essas conexões são encaminhadas quando o tempo de detecção expira. O tempo de detecção aceita uma casa decimal: clientes TLS, SSH, HTTP e semelhantes enviam o primeiro pacote milissegundos após o handshake, então com uma rota Tempo de espera bastam 0,3–1 segundo, e é só isso que VNC e conexões semelhantes esperam.

Estas conexões vão para o destino padrão: nenhuma rota corresponde; os dados não pertencem a nenhum dos protocolos acima (por exemplo, protocolos sem assinatura como Shadowsocks, VMess ou BitTorrent criptografado, e protocolos cujo primeiro pacote é só um campo de comprimento e se confunde facilmente com outros, como MongoDB ou DNS over TCP); o ClientHello não pode ser interpretado; ou o cliente não envia nada e não há rota Tempo de espera. Sem destino padrão, essas conexões são encerradas e contadas como "encerradas". Um cliente que se desconecta antes de a detecção terminar é descartado.

## Roteamento por cabeçalho de requisição {#headers}

Além de domínios, uma rota HTTP aceita **condições de cabeçalho**, por exemplo para enviar curl e navegadores a backends diferentes conforme o `User-Agent`. Nas condições de cabeçalho da rota, escreva uma linha `Nome: valor` por condição; a rota só corresponde se **todas** as suas linhas corresponderem. Na API é o campo `headers` da rota: `[{"name": "User-Agent", "value": "*curl*"}]`.

- Os valores não diferenciam maiúsculas de minúsculas; `*` corresponde a quaisquer caracteres, um valor sem `*` deve ser idêntico e um `*` sozinho significa que o cabeçalho só precisa existir. Se um cabeçalho aparece várias vezes, basta que uma ocorrência corresponda.
- No mesmo domínio, as rotas com condições de cabeçalho são avaliadas antes das sem condições, na ordem da lista; vence a primeira cujas condições todas correspondem. Se nenhuma corresponder, usa-se a rota sem condições desse domínio e depois os domínios mais amplos.
- Uma rota aceita no máximo 4 condições; um valor tem no máximo 128 caracteres e 4 `*`. Para o Host use o campo de domínios. Duas rotas ativas com o mesmo domínio e as mesmas condições são rejeitadas, pois a segunda nunca corresponderia.
- Somente o HTTP sem criptografia expõe cabeçalhos; no HTTPS criptografado esta camada vê apenas o domínio (SNI) e o ALPN. HTTP/2 em texto claro (h2c) não tem cabeçalhos HTTP/1 e só pode usar rotas sem condições de cabeçalho.
- O cliente define os cabeçalhos, então servem para distinguir tipos de cliente, não como autenticação.
- Uma regra com condições de cabeçalho lê todo o cabeçalho da requisição (até 32 KB) dentro do tempo limite de identificação antes de rotear; sem condições de cabeçalho, o roteamento ocorre assim que o Host é lido.
- O roteamento é decidido por conexão: só a primeira requisição da conexão é avaliada, e as requisições seguintes na mesma conexão keep-alive seguem para o mesmo destino. São usadas no máximo as 4 primeiras ocorrências de um cabeçalho, cada valor é cortado em 256 caracteres e um bloco de cabeçalhos acima de 32 KB é avaliado pelo que foi lido. O cliente pode montar os cabeçalhos como quiser para contornar as condições, então o roteamento por cabeçalho não serve para bloquear robôs nem como medida de segurança; para isso use o controle de acesso ou o WAF do serviço Web.

## Desativar temporariamente uma rota

Cada rota tem um interruptor à esquerda, e as linhas de rota no cartão da regra também podem ser alternadas diretamente. Uma rota desativada mantém toda a configuração, mas deixa de corresponder; as conexões que cairiam nela passam para rotas mais amplas ou para o destino padrão conforme as regras acima. Rotas desativadas ficam fora da verificação de conflitos de domínio, ALPN e protocolo, então você pode manter uma rota ativa e várias alternativas desativadas para o mesmo domínio ou protocolo e trocar de backend só pelos interruptores. Rotas desativadas continuam sendo validadas. A troca é uma atualização a quente: a escuta não é interrompida e as contagens de acertos são mantidas e continuam ao reativar. Na API, é o campo `disabled` da rota, ativada por padrão.

## Conectar aos destinos por meio de um proxy {#upstream-proxy}

Quando um destino só é acessível por um proxy, informe o endereço do proxy no campo "Conectar aos destinos por meio de um proxy" da regra: aceita endereços `http://`, `https://` e `socks5://` (`socks5h://`), com `usuário:senha@` opcional; deixe vazio para conectar diretamente; digite `update` para usar o proxy de atualização das Configurações. A configuração vale para todas as rotas da regra e para o destino padrão. Proxies HTTP e HTTPS usam um túnel CONNECT e o proxy resolve os nomes de domínio. A senha no endereço do proxy aparece mascarada na interface e na API, e enviar a máscara sem alterações mantém a senha salva.

Se o proxy estiver inacessível ou recusar a conexão, a conexão do visitante é encerrada e o motivo é registrado no log.

## Observações

- Somente TCP. O tráfego UDP, como HTTP/3 (QUIC) ou WireGuard, fica fora do roteamento; use uma regra separada para ele;
- As variantes criptografadas de SIP, Redis, AMQP, IRC e protocolos semelhantes rodam sobre TLS; roteie-as com rotas TLS por domínio ou ALPN;
- O ClientHello pode ser dividido em vários registros TLS e ter até 64 KB; as linhas de requisição de HTTP, RTSP e SIP podem ter até 8 KB, e no HTTP até 32 KB de cabeçalhos de requisição são lidos para encontrar o Host;
- Cada conexão é detectada uma única vez, então as requisições seguintes na mesma conexão HTTP keep-alive vão para o backend escolhido na primeira vez;
- O cartão da regra mostra quantas conexões cada rota e o destino padrão receberam; as entradas de depuração do log de execução registram o protocolo, o SNI, o ALPN ou o Host detectado em cada conexão;
- Ao editar uma regra com atualização a quente (observação, rotas, destino padrão, lista de IP de origem etc.), as rotas que mantêm protocolo, domínios e ALPN preservam a contagem de acertos, inclusive quando são movidas, renomeadas ou trocam de destino; rotas novas e rotas com protocolo, domínios ou ALPN alterados começam do 0; desativar e reativar ou reiniciar a regra faz todas as contagens começarem do 0;
- Alterações em rotas, destino padrão e tempo de detecção valem na hora, sem parar a escuta, e as conexões abertas continuam.
- Cada regra pode usar uma lista de permissões ou de bloqueio por IP de origem (que pode usar as listas de IP assinadas dos Serviços Web), verificada antes de identificar o protocolo: uma conexão reprovada é fechada sem ler dados e não conta como acerto de rota; os banimentos da Prevenção de intrusão têm prioridade. Editar a lista não interrompe a escuta, e o cartão da regra mostra o número de recusas. Funciona como no [Redirecionamento de portas](/pt-BR/docs/modules/portforward#controle-de-acesso-por-ip-de-origem). Cada regra também pode ter uma **Lista de bloqueio prioritário** (`ipDenyList` / `ipDenySets`) que funciona independentemente do modo de lista de permitidos ou bloqueados: uma origem que coincidir é sempre recusada, verificada antes das duas listas, e um endereço que também esteja na lista de permitidos é recusado do mesmo jeito. Aceita IPs ou sub-redes manuais e listas assinadas, para o esquema de bloquear primeiro, como assinar uma lista de IPs maliciosos e admitir só as suas sub-redes.
- A regra inteira ou uma rota individual pode usar «Exigir knock»: só origens que fizeram o knock com o fwknop podem usá-la; ao adicionar uma rota «Port Knocking» (protocolo `spa`), o cliente pode enviar o pacote de knock com `fwknop -P tcp` à mesma porta, expondo apenas essa porta. Veja [Port Knocking](/pt-BR/docs/modules/knock#gately-entries).

## Exemplo: substituindo o haproxy

Uma configuração de haproxy como esta:

```text
frontend https
    bind 192.0.2.10:443
    mode tcp
    tcp-request inspect-delay 5s
    tcp-request content accept if { req_ssl_hello_type 1 }
    use_backend ocserv if { req_ssl_sni -i tz.example.com }
    default_backend web
backend ocserv
    server ocserv 127.0.0.1:443 send-proxy-v2
backend web
    server web 127.0.0.1:8443 send-proxy-v2
```

vira uma única regra do Gately:

| Configuração | Valor |
| --- | --- |
| Protocolo | TCP |
| Endereço / porta de escuta | `192.0.2.10` / `443` |
| Rota `ocserv` | protocolo TLS, domínio `tz.example.com`, destino `127.0.0.1`, porta `443`, PROXY v2 |
| Destino padrão | `127.0.0.1`, porta de destino `8443`, PROXY v2 |

Defina o endereço de escuta como o endereço público do servidor para evitar conflito com backends que escutam em `127.0.0.1:443`. Para servir sites com o próprio Gately, adicione um listener de [Serviços Web](/pt-BR/docs/modules/web) em `127.0.0.1:8443` com "Aceitar protocolo PROXY" ativado e `127.0.0.0/8` nas origens PROXY confiáveis. Pare o haproxy antes de ativar a regra, pois apenas um programa pode escutar na porta.

Não é preciso uma porta extra: escolha «Listener web local» como destino de uma rota ou do destino padrão e a conexão é entregue a esse listener web dentro do processo. Ela não passa por um socket de loopback, o serviço web não precisa de uma porta `8443` separada, nenhum protocolo PROXY é configurado e o site vê o IP real do visitante. Com essa opção, endereços de destino, portas e protocolo PROXY não são informados, e a conexão é encerrada se o listener não estiver em execução. Vale para HTTPS e HTTP sobre TCP; o tráfego UDP do HTTP/3 ainda precisa de uma regra própria.

## Exemplo: substituindo o sslh

Estes argumentos do sslh:

```text
sslh --listen 0.0.0.0:443 --timeout 2 \
     --ssh 127.0.0.1:22 --openvpn 127.0.0.1:1194 --tls 127.0.0.1:8443
```

viram uma única regra do Gately:

| Configuração | Valor |
| --- | --- |
| Protocolo | TCP |
| Endereço / porta de escuta | vazio / `443` |
| Tempo de detecção | `2` |
| Rota `ssh` | protocolo SSH, destino `127.0.0.1`, porta `22` |
| Rota `vpn` | protocolo OpenVPN, destino `127.0.0.1`, porta `1194` |
| Rota `web` | protocolo TLS, sem domínios, destino `127.0.0.1`, porta `8443` |
| Rota `vnc` (opcional) | protocolo Tempo de espera, destino `127.0.0.1`, porta `5900` |

Por padrão, o sslh envia as conexões ao SSH quando o tempo limite expira. O Gately reconhece o SSH na hora pela string de versão `SSH-`, então o tempo limite pode levar a um serviço em que o servidor envia primeiro, como o VNC. Você pode continuar adicionando rotas RDP, SOCKS e HTTP ou dividir o TLS entre vários backends por domínio.

## Atualizando a partir do redirecionamento de portas

O roteamento por protocolo era antes o modo "Roteamento SNI" das regras de redirecionamento de portas. Na primeira inicialização após a atualização, as regras de roteamento SNI do redirecionamento de portas passam automaticamente para o módulo Roteamento por protocolo: cada regra mantém sua chave, nome, estado de ativação, grupo e todas as rotas, e as rotas antigas se tornam rotas TLS. Se o módulo de redirecionamento de portas estava desativado, o Roteamento por protocolo também fica desativado, e os tokens de API com acesso ao redirecionamento de portas recebem o mesmo nível de acesso ao Roteamento por protocolo.

Depois da migração, gerencie essas regras por `/api/protoroute/rules`: o campo de rotas passa de `sniRoutes` para `routes` e o campo `mode` deixa de ser usado; regras de roteamento enviadas para `/api/portforward/rules` são recusadas. As métricas agora são `gately_protoroute_*`; veja [Monitoramento](/pt-BR/docs/reference/monitoring).

## Liberar porta no firewall {#auto-firewall}

Com «Liberar porta no firewall» ativado, o Gately libera no firewall deste host apenas as portas em que a regra está escutando: portas consecutivas viram uma única regra, IPv4 / IPv6 seguem os protocolos da regra e, com um endereço de escuta definido, só as conexões para esse endereço são liberadas. A liberação é removida quando a regra é desativada ou excluída. Veja [Serviços Web · Liberar porta no firewall](/pt-BR/docs/modules/web#auto-firewall) para quando usar, firewalls suportados e como liberar portas manualmente.

## Dica de implantação

O roteamento por protocolo escuta diretamente nas portas do host; em implantações com Docker, recomendamos `--network host`.

## Grupos e ordenação

As regras podem ter um "Grupo". Agrupamento, ordenação e busca funcionam como no [Redirecionamento de portas](/pt-BR/docs/modules/portforward#grupos-e-ordenacao); a caixa de busca filtra por nome, grupo, porta de escuta, destino, domínio ou protocolo da rota.
