# DNS dinâmico (DDNS)

O IP público de uma banda larga residencial muda com o tempo. O DDNS atualiza os registros DNS automaticamente depois de uma mudança de IP, para que o seu domínio sempre aponte para o endereço atual.

## Provedores compatíveis

Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod, Huawei Cloud, GoDaddy, Porkbun, dynv6, DuckDNS, Amazon Route 53, OVHcloud, Gandi, NS1, Bunny DNS, Namecheap, DynDNS2, Tencent Cloud EdgeOne, Alibaba Cloud ESA, Baidu AI Cloud, Volcano Engine, DNS.LA, Rainyun, Now.cn, Eranet, Tnet.hk, HiPM DNSMgr, Vercel, NameSilo, Dynadot, Spaceship, Name.com, Gcore, ClouDNS, deSEC e um callback personalizado (para provedores sem suporte embutido ou endpoints próprios).

| Provedor | Credenciais | Pode ser usado na validação DNS de certificados |
| --- | --- | --- |
| DuckDNS | Token | Sim |
| Amazon Route 53 | Access Key ID / Secret Access Key, ID da zona hospedada opcional | Sim |
| OVHcloud | Application Key / Secret e Consumer Key, endpoint ovh-eu / ovh-ca / ovh-us | Sim |
| Gandi | Personal Access Token | Sim |
| NS1 | API Key | Sim |
| Bunny DNS | Account API Key | Sim |
| Tencent Cloud EdgeOne | SecretId / SecretKey | Sim |
| Alibaba Cloud ESA | AccessKey ID / AccessKey Secret | Sim |
| Baidu AI Cloud | AccessKey ID / SecretAccessKey | Sim |
| Volcano Engine | Access Key ID / Secret Access Key | Sim |
| DNS.LA | APIID / APISecret | Sim |
| Rainyun | API Key | Sim |
| Now.cn | AccessInstanceID / AccessKeySecret | Sim |
| Eranet | AccessInstanceID / AccessKeySecret | Sim |
| Tnet.hk | AccessInstanceID / AccessKeySecret | Sim |
| HiPM DNSMgr | Base URL / API Token | Sim |
| Vercel | Access Token | Sim |
| NameSilo | API Key | Sim |
| Dynadot | Senha do Dynamic DNS | Não |
| Spaceship | API Key / API Secret | Sim |
| Name.com | Username / API Token | Sim |
| Gcore | Permanent API Token | Sim |
| ClouDNS | Auth ID / Auth Password | Sim |
| deSEC | API Token | Sim |
| Namecheap | Senha de Dynamic DNS do domínio (somente registros A) | Não |
| DynDNS2 | Usuário, senha e URL de atualização; para No-IP, Dynu e outros serviços compatíveis com o protocolo dyndns2 | Não |

## Credenciais salvas {#saved-credentials}

Salve uma vez as credenciais de um provedor DNS e reutilize-as em tarefas DDNS, certificados e Site rápido. Adicione-as em "Mais → Credenciais DNS" na página DNS dinâmico ou em "Credenciais DNS" na página Certificados SSL, com nome, provedor e credenciais de API.

- Ao editar uma tarefa DDNS ou um certificado, escolha "Credencial salva" em "Credencial" e selecione uma; o provedor segue a credencial escolhida. "Digitar" mantém os campos no formulário, como antes.
- Quando há credenciais, novas tarefas, certificados e o Site rápido pré-selecionam a primeira utilizável. Certificados e Site rápido listam só provedores com validação DNS.
- No modo manual, "Salvar como credencial" guarda o que foi digitado (inclusive um segredo já salvo) como credencial e muda o formulário para ela.
- Após alterar uma credencial, as tarefas DDNS que a usam ressincronizam na hora, e os certificados a usam na próxima emissão ou renovação. O "Status do proxy" do Cloudflare no nível da tarefa também fica na credencial.
- A lista mostra quantas tarefas ou certificados usam cada credencial. Uma credencial em uso não pode ser excluída nem trocar de provedor.
- As credenciais ficam em `dnscreds.json` no diretório de configuração e entram nos backups. Tokens de API precisam do escopo `dnscreds` para ler ou alterar; ver um segredo exige permissão de escrita.

## TTL, estado do proxy da Cloudflare e callback personalizado {#ttl}

- **TTL**: com TTL 0, registros novos recebem o padrão do provedor (varia de provedor para provedor, por exemplo 1, ou seja «Automático», na Cloudflare), e atualizações mantêm o TTL existente ou usam o padrão conforme a API do provedor; com TTL 0, um registro cujo valor não mudou não é regravado só porque o TTL no provedor é diferente.
- **Estado do proxy da Cloudflare**: com a Cloudflare como provedor, «Estado do proxy» na aba Básico oferece «Não alterar», «Com proxy (nuvem laranja)» e «Somente DNS (nuvem cinza)». Com proxy ou Somente DNS ajusta os registros existentes para esse estado a cada sincronização; «Não alterar» deixa o estado do proxy dos registros existentes como está, e os novos são criados sem proxy. Na aba Registros cada registro A, AAAA ou CNAME também pode ser definido como Com proxy ou Só DNS, sobrepondo a configuração da tarefa; o padrão é «Da tarefa». Com o proxy ativo os visitantes chegam à Cloudflare e só as portas HTTP/HTTPS comuns funcionam; para um NAS pessoal o normal é Somente DNS. Depois de alterar e salvar, a próxima verificação sincroniza de novo. Registros com proxy usam sempre TTL 1 (Automático).
- **Callback personalizado**: o endereço de callback, os cabeçalhos e o corpo da requisição podem usar as variáveis `{ip}`, `{domain}` (domínio completo), `{subDomain}` (registro de host), `{zone}` (domínio raiz), `{recordType}`, `{ttl}` (600 quando o TTL é 0) e `{timestamp}` (hora Unix atual em segundos); valores colocados no endereço são codificados para URL.

## Como o IP é obtido

- **URL**: consulta um endereço de verificação de IP público (substitua por qualquer serviço ou hospede o seu);
- **Interface de rede**: lê diretamente o endereço de uma interface de rede específica, indicado para dispositivos que já têm IP público;
- **Comando**: executa um comando e usa a saída dele, indicado para ambientes de rede incomuns;
- **Concessão DHCPv6** (somente IPv6): quando o Gately roda em um roteador OpenWrt, obtém o endereço IPv6 atual de um dispositivo da LAN nas concessões DHCPv6 do odhcpd pelo DUID, para criar registros AAAA de dispositivos da LAN. Ao editar a tarefa, escolha o dispositivo na lista de concessões (mostra nome de host, DUID e endereço atual) ou informe o DUID diretamente se o dispositivo estiver offline. As concessões são lidas primeiro com `ubus call dhcp ipv6leases` e, se não for possível, do arquivo de concessões do odhcpd (`dhcp.odhcpd.leasefile`, padrão `/tmp/odhcpd.leases`). Com a regex de filtro vazia, apenas endereços públicos são usados; para usar uma ULA (`fd00::/8`) ou endereço link-local, selecione-o com uma regex como `^fd`. Se o dispositivo tiver vários endereços, vence o de maior validade restante.

IPv4 e IPv6 são compatíveis.

## Variáveis no valor do registro {#record-vars}

Os valores de registro podem usar estas variáveis, substituídas pelos valores atuais a cada sincronização:

- `{ipv4Addr}`, `{ipv6Addr}`: os endereços IPv4 e IPv6 obtidos pela tarefa (usados por padrão quando o valor de um registro A ou AAAA fica vazio);
- `{STUN_nome da regra_PORT}`, `{STUN_nome da regra_IP}`, `{STUN_nome da regra_ADDR}`: porta pública, IP e IP:porta atuais de uma regra STUN; o nome da regra pode conter sublinhados. Por exemplo, um registro TXT `port={STUN_ssh_PORT}` ou um registro A `{STUN_ssh_IP}`.

Quando o endereço público de uma regra STUN muda, as tarefas que a usam sincronizam na hora, sem esperar a próxima verificação. Enquanto a regra estiver desativada ou ainda não tiver atravessado o NAT, o registro é ignorado naquela rodada e o estado dele mostra o motivo. As variáveis STUN também podem ser usadas no Webhook da tarefa. Quando aparecem só no Webhook, ele é chamado mesmo assim uma vez depois que o endereço muda. A chave (key) da regra pode substituir o nome.

## Adicionar registros em lote {#batch}

Na aba de registros do editor da tarefa, clique em **Adicionar em lote** e informe um domínio por linha:

- Um domínio completo, ou só o host (como `emby`), adicionado sob a **zona padrão**;
- Domínios completos são divididos primeiro pela zona padrão e pelas zonas dos registros existentes; senão, pelo sufixo público (como `example.com.cn`); confira a divisão na prévia;
- Tipo e valor podem vir após o domínio. Sem tipo, é adicionado um registro para cada tipo marcado (A, AAAA) com o valor `{ipv4Addr}` ou `{ipv6Addr}`; um endereço IP sozinho é adicionado como A ou AAAA conforme o endereço;
- TTL, linha e observação valem para todos os registros adicionados. Linhas vazias e iniciadas por `#` são ignoradas, e `https://`, porta e caminho colados por engano são removidos.

```text
www.example.com
nas.example.com
emby
v6.example.com AAAA
cdn.example.com CNAME target.example.net
_ssh.example.com TXT port={STUN_ssh_PORT}
fix.example.com 203.0.113.10
```

Linhas que duplicam registros existentes são ignoradas. Linhas inválidas são listadas com o número e precisam ser corrigidas antes de adicionar. Os registros aparecem na tabela do editor e passam a valer ao salvar a tarefa.

## Notificações

Um Webhook pode ser chamado quando o IP muda ou a sincronização falha. Se o endereço de callback não for alcançável diretamente, escolha em "Proxy" do Webhook o proxy global de atualização ou informe um endereço de proxy com `http://`, `https://` ou `socks5://`; a travessia STUN e as requisições HTTP das tarefas agendadas têm a mesma opção.

**Enviar teste**, na aba Webhook, chama uma vez com o que está preenchido agora (sem precisar salvar ou ativar antes): IPv4 / IPv6 são obtidos das fontes de IP da tarefa e variáveis de domínio como `{successDomains}` usam como exemplo os registros ativados da tarefa. A janela de resultado lista o valor de cada variável (os que ainda não podem ser obtidos são marcados como "Exemplo"), a requisição realmente enviada (URL, cabeçalhos e corpo após a substituição) e a resposta, e aponta nomes de variáveis com erro de digitação e regras STUN referenciadas que ainda não têm endereço público.

A notificação de falha de sincronização (`ddns.failed`) só é enviada após 3 rodadas consecutivas com falha, ou 2 rodadas com falha que abranjam mais de 5 minutos, e apenas uma vez por sequência de falhas; uma sincronização bem-sucedida zera a contagem. O log continua registrando cada falha. Chamadas à API do provedor de DNS que falham com HTTP 5xx, tempo esgotado ou erro de conexão são repetidas no local até 2 vezes com uma breve espera; 4xx não é repetido.

## Observações {#remark}

Os registros podem ter uma observação, gravada no provedor DNS na sincronização e visível na lista de registros do painel do provedor. Se a observação do registro estiver vazia, usa-se a da tarefa; se as duas estiverem vazias, a observação existente no provedor não é alterada. Mudar só a observação também dispara uma sincronização. O que passar de 100 caracteres não é gravado (limite do plano gratuito da Cloudflare). Na Alibaba Cloud a observação aceita 50 caracteres entre chinês, letras do alfabeto inglês, dígitos e `_ - , . ，。`; espaços e outros símbolos viram sublinhados.

Provedores que recebem observações: Alibaba Cloud, Cloudflare, Tencent Cloud, DNSPod (China e internacional) e Huawei Cloud. Nos demais, a observação fica salva apenas no Gately.

## Excluir registros e tarefas {#delete}

Ao excluir um registro (o ícone de excluir à direita do registro na lista, ou removendo um registro salvo no editor e salvando) ou uma tarefa, uma caixa de confirmação permite marcar "Excluir também no provedor DNS":

- Se marcada, os registros no provedor são excluídos primeiro, e a configuração do Gately só é excluída se todos derem certo; se algum falhar, o motivo é exibido e a configuração do Gately não muda, então você pode tentar de novo ou desmarcar a opção;
- Só o registro sincronizado pelo Gately é excluído: o que tem o mesmo nome e tipo (e linha) e o valor da última sincronização do Gately;
- Nada é excluído, e o motivo é exibido, quando o Gately ainda não sincronizou o registro (valor desconhecido), quando o valor no provedor difere da última sincronização (por exemplo, após uma alteração no console) ou quando um provedor que gerencia conjuntos de registros (Huawei Cloud, Route 53, Gandi, NS1, GoDaddy) ainda tem outros valores no conjunto; sincronize uma vez antes ou resolva no console do provedor;
- Um registro que já não existe no provedor conta como sucesso;
- Ao remover um registro editando uma tarefa com a opção marcada, a configuração a ser salva é validada antes, e os registros no provedor não são excluídos se a validação falhar;
- O DuckDNS só consegue limpar A e AAAA juntos. Quando apenas um é excluído, o Gately grava o outro endereço de volta logo em seguida, então o domínio fica sem registros por um instante. Antes disso, o endereço atual é conferido no DNS autoritativo do DuckDNS; se a rede local interceptar o DNS de saída e não for possível conferir, nada é excluído;
- Namecheap, DynDNS2 e o callback personalizado não têm API de exclusão, então a opção não aparece e o registro no provedor precisa ser excluído manualmente.

O estado padrão da caixa é definido nas Configurações globais.

## Configurações globais {#settings}

As Configurações globais no menu "Mais" do cabeçalho da página contêm:

- **Ativar módulo**: enquanto desativado, o IP não é verificado e nenhum registro DNS é atualizado;
- **Excluir também no provedor**: estado padrão da caixa "Excluir também no provedor DNS" ao excluir um registro ou tarefa. Fica desmarcada por padrão e pode ser alterada a cada exclusão.

## Recomendações

- Crie, no provedor de DNS, uma chave de subconta limitada à edição de registros DNS e evite usar a chave da conta principal;
- Depois de criar uma tarefa, clique em "Forçar sincronização" para confirmar que o registro foi atualizado;
- Para remover um registro que não é mais necessário, clique no ícone de excluir à direita dele na lista, sem abrir o editor; a tarefa mantém pelo menos um registro, e como excluir também o registro DNS no provedor está em [Excluir registros e tarefas](#delete);
- Com a lista de tarefas vazia, você pode começar por um caso comum: "Cloudflare, IPv4 residencial", "Alibaba Cloud, IPv4 + IPv6" ou "DNSPod, somente IPv6", que abrem um formulário de tarefa já preenchido;
- Os registros de host são salvos e enviados aos provedores em minúsculas (inclusive em configurações antigas); os valores A / AAAA são comparados como endereços, então um IPv6 devolvido na forma expandida ou em maiúsculas não conta como mudança;
- O endereço de consulta do IP público não depende mais de nenhum serviço operado pelo projeto e pode ser trocado em uma tarefa a qualquer momento.

## Grupos e ordenação

Você pode atribuir um "Grupo" (até 64 caracteres) às tarefas. A lista mostra os grupos como seções recolhíveis: os grupos aparecem na ordem em que surgem pela primeira vez, os itens sem grupo ficam por último e o estado recolhido é guardado no navegador. A caixa de busca no topo da página filtra tarefas e registros: quando o nome, o grupo, a observação ou o provedor de uma tarefa corresponde, todos os registros dela aparecem; caso contrário, aparecem só os registros cujo domínio, tipo, grupo, observação ou valor atual corresponde. Durante a busca, os cartões de tarefa e os grupos de registros recolhidos se expandem automaticamente.

Clique em "Ordenar" para entrar no modo de ordenação. Use as setas para subir ou descer itens ou mover grupos inteiros. Marque vários e arraste qualquer um deles para movê-los juntos; ao soltá-los sobre um item ou o cabeçalho de outro grupo, eles passam para esse grupo. A barra de ferramentas move de uma vez os itens marcados para um grupo, ou os tira do grupo quando o nome fica vazio. A ordem e os grupos só afetam a lista, e ao alterá-los as tarefas não são reiniciadas.

Passe o mouse sobre o cabeçalho de um grupo e clique no lápis para renomeá-lo: todos os itens passam para o novo nome e mantêm posição e ordem. Escolher um nome já usado junta os dois grupos após uma confirmação.
