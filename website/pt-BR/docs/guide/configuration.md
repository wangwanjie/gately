# Configuração e opções de execução

## Parâmetros de linha de comando

| Parâmetro | Descrição |
| --- | --- |
| `-c` | Diretório de configuração; também pode ser definido pela variável de ambiente `GATELY_CONFIG_DIR` |
| `-listen` | Substitui o endereço de escuta da interface de administração, por exemplo `:16680` |
| `-safe-path` | Substitui a entrada de segurança da interface de administração, por exemplo `-safe-path /x7k2`. Tem prioridade sobre o valor do arquivo de configuração; ao salvar outras configurações o valor do arquivo é mantido, e uma entrada alterada na interface passa a valer quando o parâmetro é removido. Um valor inválido é ignorado com um aviso no log do sistema. O plugin LuCI do OpenWrt o usa para definir a entrada de segurança |
| `-apply` | Diretório de configuração declarativa; também pode ser definido pela variável de ambiente `GATELY_APPLY_DIR`, veja abaixo |
| `-gateway-socket` | Serve também a interface de administração neste socket Unix, por exemplo para o gateway unificado do fnOS |
| `-gateway-prefix` | Prefixo de caminho usado ao acessar pelo gateway, por exemplo `/app/gately` |
| `-api-docs` | Exporta a documentação da API (`openapi.json` e `API.md`) para o diretório indicado e encerra |
| `-version` | Exibe a versão |

| Variável de ambiente | Descrição |
| --- | --- |
| `GATELY_INITIAL_PASSWORD` | Senha inicial do administrador na primeira inicialização (no mínimo 8 caracteres); se não for definida, vale a senha padrão `gately.cn`; sem efeito se a conta já existir. Se tiver menos de 10 caracteres ou for fraca, será exigida a troca no primeiro login |
| `GATELY_LANG` | Código de idioma lido primeiro quando o idioma do servidor é "Seguir o sistema"; depois são lidos `LC_ALL`, `LC_MESSAGES` e `LANG`, nessa ordem |
| `GATELY_LOG_LEVEL` | Nível mínimo dos logs de execução registrados: `debug`, `info`, `warn` ou `error`. Vale quando "Nível de log" em "Configurações de logs" da página Logs é "Padrão"; `info` quando não definida |
| `GOMEMLIMIT` | Limite flexível de memória do runtime do Go. Quando não definida e o cgroup do contêiner limita a memória (por exemplo, com `docker run --memory`), o Gately a define na inicialização como 90 % desse limite, para que o coletor de lixo se ajuste antes de o kernel encerrar o processo por falta de memória; se definida explicitamente (inclusive `off`), prevalece o valor definido, e em hosts sem limite de memória o comportamento padrão do Go é mantido |

## Diretório de configuração

Toda a configuração fica no diretório de configuração, com um arquivo de texto simples `<name>.json` por módulo, gravado de forma atômica com permissão 0600. Isso permite:

- Inspecionar tudo com qualquer editor de texto;
- Manter o diretório no git, auditar cada alteração com diffs e fazer rollback a qualquer momento;
- Fazer backup simplesmente copiando o diretório.

::: warning Atenção
O `ssl.json` contém chaves privadas de certificados. Antes de versioná-lo, confirme que o repositório é privado ou adicione o arquivo à lista de ignorados.
:::

**Configurações → Geral → Uso de armazenamento** mostra a capacidade da partição que contém o diretório de configuração, o tamanho total do diretório de configuração e o uso por finalidade: logs de execução, auditoria de visitantes, log de auditoria de operações, histórico de configuração, backups de configuração, dados de proteção, fila de reenvio de notificações (`notify/`), dados de rede overlay, listas de IP, certificados, banco GeoIP, programas gerenciados (`bin/`), dados do File Browser (`filebrowser/`), dados e cache do rclone (`rclone/`), arquivos de configuração (incluindo projetos Docker Compose em `compose/`) e outros, para saber o que está enchendo o disco. Só tamanhos são contados e links simbólicos não são seguidos; um **Diretório de logs** fora do diretório de configuração aparece à parte e não conta no tamanho dele. A contagem é feita ao abrir a aba; clique em **Atualizar** para contar de novo.

## Configuração declarativa {#apply}

Com `-apply <diretório>`, a cada inicialização os arquivos `<nome>.json` desse diretório são copiados por cima dos do diretório de configuração; arquivos com conteúdo idêntico não são reescritos. Isso é útil para distribuir a configuração de forma centralizada a partir de um repositório git, de um ConfigMap do Kubernetes ou de scripts de implantação.

- Antes de gravar, verifica-se se cada arquivo é JSON válido; se algum for inválido, a inicialização é recusada;
- `account.json` e `tokens.json` não podem ser sobrescritos: contas e tokens só são gerenciados na interface de administração;
- O conteúdo antigo sobrescrito fica salvo no [histórico de configuração](/pt-BR/docs/guide/audit) e pode ser revertido a qualquer momento.

## Diretório de programas externos

Tailscale, frp, cloudflared, File Browser e rclone gerenciam os programas externos oficiais. O Gately procura cada executável nesta ordem:

1. O caminho definido nas configurações do módulo;
2. O subdiretório `bin/` do diretório de configuração;
3. O `PATH`.

A página de cada módulo permite instalar, atualizar e reverter online; o programa fica em `bin/` e as versões anteriores em `bin/.versions/`. Veja os detalhes em [Instalação, atualização e reversão online](/pt-BR/docs/modules/tunnels#install). Você também pode colocar os binários no diretório de configuração por conta própria, em implantações com Docker por exemplo `./gately-data/bin/frpc`; o Tailscale precisa de `tailscale` e `tailscaled`.

## Logs de execução {#runtime-logs}

Os logs do sistema e os logs de execução de cada módulo são gravados por padrão em `logs/` no diretório de configuração; depois de reiniciar ou atualizar, continuam disponíveis na aba "Logs de execução" da página "Monitoramento e diagnóstico → Logs" e na página de cada módulo:

- Um arquivo JSON Lines por origem: `logs/<ID do módulo>.log`, e os do sistema em `logs/gately.log`. Na inicialização, as entradas mais recentes, até "Linhas de log retidas", são restauradas do arquivo;
- Novas entradas são gravadas em lote com no máximo 1 segundo de atraso. Quando um arquivo passa do limite (2 MB por padrão), ele é rotacionado para `.1` e só esse arquivo anterior é mantido, então cada origem ocupa no máximo o dobro do limite;
- Os logs de acesso do Serviço Web são volumosos e costumam ser revistos depois, por isso são arquivados por dia: quando o arquivo atual vira o dia (ou passa de um quarto do tamanho total, no máximo 16 MB), ele é renomeado para `logs/webservice.<hora de início>.log` e compactado em segundo plano para `.log.gz`; os arquivos mais antigos são apagados conforme "Retenção dos logs de acesso (dias)" (7 por padrão) e "Tamanho total dos logs de acesso (MB)" (arquivo atual mais todos os arquivos compactados, 32 MB por padrão e no máximo 5% da partição onde ficam os logs);
- Cada módulo registra as origens de log que já apareceram em `logs/<ID do módulo>.sources`, mantido após reiniciar;
- Em "Configurações de logs", no canto superior direito da aba "Logs de execução" (no celular, no menu "Mais" da área de logs), você pode desativar "Salvar logs em disco", alterar "Limite do arquivo de log", "Retenção dos logs de acesso (dias)" e "Tamanho total dos logs de acesso (MB)", ou mudar o "Diretório de logs" para outro caminho absoluto (por exemplo, um diretório num disco externo; se não existir, é criado com acesso só para o usuário com que o Gately roda), com efeito imediato. Depois de mudar o diretório, os logs novos vão para o novo diretório e os arquivos do antigo ficam onde estão. Com a gravação em disco desativada, os logs ficam apenas na memória e são apagados ao reiniciar;
- "Encaminhar para syslog" envia em tempo real os logs do sistema e dos módulos para um servidor syslog, como rsyslog, syslog-ng ou a central de logs de um NAS. É independente da gravação em disco: roteadores com pouco armazenamento podem desativá-la e apenas encaminhar. O endereço aceita porta (padrão 514); escolha UDP ou TCP, formato RFC 5424 ou RFC 3164, a categoria (padrão `local0`) e o nível de encaminhamento; "Enviar teste" envia um log com os valores preenchidos. O nome do aplicativo é `gately` e o texto é "[módulo] [origem] mensagem"; o RFC 5424 também leva campos estruturados como IP, domínio e código de status, e mensagens acima de 8000 bytes são truncadas. Se o servidor estiver indisponível, o Gately tenta novamente de forma automática e retém até 1 MB de logs; o excedente é descartado e informado após a recuperação. O UDP não confirma o recebimento, portanto as perdas passam despercebidas. O tráfego não é criptografado, use-o em uma rede confiável. Os logs enviados, pendentes e descartados e a última falha aparecem na aba "Armazenamento";
- "Nível de log" define quais logs de execução são registrados. O padrão é "Info e acima": logs de depuração não são registrados e não chegam às páginas de logs, aos arquivos de log nem à saída de erro padrão. A linha por conexão do encaminhamento de portas e do roteamento por protocolo, as desconexões de clientes e as falhas de handshake TLS de domínios alheios são de nível depuração; para vê-las, mude "Nível de log" para "Depuração e acima (tudo)". A mudança entra em vigor assim que é salva e adiciona uma carga perceptível com muitas conexões. Os logs de acesso dos serviços web são de nível info e deixam de ser registrados com "Aviso e acima" ou "Somente erros". A variável de ambiente `GATELY_LOG_LEVEL` também define o nível; um nível específico escolhido nas configurações tem prioridade;
- Os logs de execução também são enviados à saída de erro padrão (o que `docker logs` e `journalctl` mostram), no idioma do servidor. Essa saída é gravada em lotes em segundo plano e concluída antes de o processo encerrar normalmente ou reiniciar; quando a saída de erro padrão está bloqueada ou lenta demais e há mais de 1 MB pendente, as novas linhas são descartadas e uma linha informa quantas, sem afetar as páginas de logs nem os arquivos de log. O driver de log padrão do Docker não limita o tamanho dos logs do contêiner; o exemplo de implantação [docker-compose.yml](https://github.com/wangwanjie/gately/blob/main/deploy/docker-compose.yml) define um limite com `max-size` e `max-file` em `logging.options`;
- A opção de limpar fica no fim do menu "Mais" da área de logs, com o texto "Limpar todos os logs de 〈módulo〉": exclui os registros em memória, os arquivos de log, os arquivos de histórico, os arquivos compactados e a lista de origens de todos os objetos do módulo, independente dos filtros atuais; a confirmação fica focada em "Cancelar" por padrão, e a opção não aparece para o log do sistema, contas somente leitura nem nas caixas de diálogo de logs de sites. Para só testar de novo, use "A partir de agora" logo abaixo, sem precisar limpar;
- A aba "Armazenamento" em "Configurações de logs" mostra a situação real em disco: espaço livre no diretório de logs e na partição (aviso quando restar menos de 5% ou 200 MB), número de entradas em memória por módulo, tamanho dos arquivos de log, registro mais antigo e mais recente, nível efetivo, política de arquivamento e o motivo da última falha ao gravar em disco; também explica os possíveis motivos quando um log não é encontrado (não coletado, expirado, filtrado ou falha na consulta);
- Para investigar um problema, use "Ativar logs de depuração temporariamente" no menu "Mais" da área de logs: vale só para o módulo atual, por padrão 30 minutos, e o servidor volta sozinho ao nível das configurações quando o prazo acaba ou o Gately reinicia; mudanças nas configurações de log durante esse período não afetam esse módulo;
- Os backups de configuração não incluem `logs/` nem o log de auditoria `audit.log`.

### Visualizar e filtrar {#log-filter}

A aba "Logs de execução" da página "Logs", o cartão de logs no fim de cada página de módulo e a caixa de diálogo de logs de cada objeto usam o mesmo visualizador. As condições abaixo podem ser combinadas; as mudanças valem na hora e só entram as novas entradas que correspondem:

- Nível e origem (a lista mostra todas as origens da configuração do módulo e as que já apareceram nos logs, por exemplo todos os listeners do Serviço Web, inclusive os que ainda não tiveram acesso ou cujos logs estão só em disco; também dá para digitar);
- Palavras-chave: termos separados por espaço devem corresponder todos, aspas duplas agrupam uma frase e um `-` inicial exclui um termo, por exemplo `GET "timeout" -debug`; as correspondências ficam destacadas. Com a interface em outro idioma, pesquise pelo texto traduzido que aparece na tela;
- Excluir: entradas que contêm qualquer um dos termos ficam ocultas, junto com as palavras-chave; a escrita é a mesma (separado por espaço, aspas duplas para frases), por exemplo `debug "health check"`. Para excluir um termo que começa com `-`, coloque-o entre aspas duplas, como `"-v"`;
- IP em Mais filtros: endereço completo, faixa (como `10.0.0.0/8`) ou parte do endereço, separados por vírgula; quando a entrada não tem um campo de IP próprio, os endereços são reconhecidos no texto, então também funciona com falhas de login e logs da proteção contra intrusão; o prefixo `!` ou `-` exclui, por exemplo `!1.2.3.4, !10.0.0.0/8` oculta essas origens, e pode ser combinado com itens incluídos (`10.0.0.0/8, !10.0.0.5`);
- Intervalo de tempo em Mais filtros: dos últimos 15 minutos aos últimos 7 dias, ou início e fim personalizados;
- A barra de ferramentas do Serviço Web também tem duas chaves de exibição que afetam só o que é mostrado (os logs continuam salvos e a escolha fica gravada no navegador): Ocultar origens banidas oculta as requisições rejeitadas porque a origem está banida (atrás de uma CDN, os banimentos do kernel não valem para as conexões da CDN, então visitantes banidos são rejeitados na camada web e deixam registros 403 / 444), e também todas as requisições de origens que continuam banidas, incluindo as que causaram o banimento (voltam a aparecer quando o banimento é removido ou expira); Ocultar requisições do painel oculta as requisições com uma sessão do painel de administração desta instância, como a consulta periódica da página de logs ao abrir o painel por um site do Serviço Web, e vem ativada por padrão. Esses registros trazem a etiqueta "Bloqueado por=Banido" ou "Usuário do painel=…", e os parâmetros da API são `hideBanned=1` e `hideAdmin=1` (só contam sessões de administrador, não contas somente leitura; requisições bloqueadas nunca recebem a etiqueta de usuário do painel);
- Os logs do Serviço Web também podem ser filtrados por nome do site ou domínio e por código de status (`404`, `4xx`, `500-599`, separados por vírgula); os do Firewall WAF, por domínio, e as detecções registram o domínio e o ID da regra.

Clique numa origem do log, ou numa etiqueta como "Site=…" ou "Domínio=…" no fim da linha, para filtrar por esse valor; nos logs do Serviço web, clicar em "Site=…" compara o nome do site por completo, a barra de ferramentas mostra uma etiqueta removível "Site: …" (parâmetro de API `site`) e sites de nome parecido não entram no resultado. A API também aceita o parâmetro `listener` (chave do listener, correspondência exata); quando dois listeners têm o mesmo nome, os nomes de origem no log recebem o endereço de escuta, por exemplo `HTTPS (0.0.0.0:443)` e `HTTPS ([::]:443)`, e nomes únicos continuam iguais. Quando as entradas em memória não bastam, Carregar logs anteriores continua pelo histórico guardado nos arquivos de log (inclusive os arquivos compactados do Serviço Web; ao filtrar por período, os arquivos fora do período são pulados); com a gravação de logs em disco ativada, a filtragem não fica limitada ao número de linhas mantidas. `GET /api/logs` e `GET /api/<módulo>/logs` aceitam os mesmos parâmetros de filtro; veja a [referência da API](/pt-BR/docs/reference/api-reference).

A altura da área de logs pode ser ajustada: arraste a barra abaixo dela (em telas sensíveis ao toque, pressione e arraste), clique duas vezes na barra para restaurar a altura padrão ou use as setas quando a barra estiver em foco. Os cartões de logs das páginas e a caixa de diálogo de logs do site lembram suas alturas separadamente, no navegador atual. O botão de tela cheia à direita da barra de ferramentas faz os logs ocuparem a janela inteira; clique de novo ou pressione Esc para sair. Enquanto você rola o histórico para cima, os novos logs continuam sendo adicionados, mas não puxam a visualização de volta para o fim; no canto inferior direito aparece "Ir para o mais recente" com a quantidade de logs que chegaram. Voltar ao fim ou clicar no botão retoma a rolagem automática.

### Testar de novo, estado ao vivo e leitura {#log-reading}

- "A partir de agora": define como limite a última entrada deste módulo neste momento (sem aplicar os filtros) e mostra só os logs novos depois dela; abaixo da barra de ferramentas aparece "Somente após hh:mm:ss · Mostrar histórico". Filtros, paginação, cópia e exportação respeitam esse limite; os logs em si não são afetados, e "Mostrar histórico" desfaz o limite a qualquer momento. Se o limite por sequência não puder continuar depois de um reinício do serviço, a exibição passa a filtrar pelo horário em que o limite foi criado, com um aviso. "Mais → Inserir separador de teste" insere no ponto atual um separador que pode ser renomeado ou removido, existindo apenas nesta visualização;
- O status à direita da barra de ferramentas mostra "Ao vivo / Navegando / Pausado / Consulta do histórico / Falha na atualização": clicar pausa a exibição, mantendo a tela e a seleção paradas enquanto os logs novos ficam em espera (a contagem aparece no botão; passando de 2000, um aviso é exibido e, ao retomar, a página mais recente é buscada, deixando uma lacuna que pode ser carregada clicando); um intervalo de tempo fixo no passado não continua consultando; se a rede cair, o conteúdo já carregado é mantido, mostrando a hora do último sucesso e permitindo nova tentativa, com deduplicação ao reconectar;
- Em "Mais" é possível alternar entre as exibições Confortável, Compacta e Texto bruto (o Serviço Web também tem "Tabela de requisições", com colunas por código de status, método, endereço, duração, backend e visitante), além de quebra de linha automática, mostrar milissegundos e mesclar duplicados adjacentes (só mescla quando origem, nível, mensagem e todos os campos são iguais, mostrando a contagem e o período, com opção de expandir ou copiar um item ou o grupo inteiro). O modo Texto bruto mostra o texto original gravado pelo servidor, sem tradução. Mensagens longas ficam recolhidas por padrão, mensagens com JSON ou stack trazem uma marca e podem ser formatadas nos Detalhes;
- O botão Detalhes no fim da linha (toque direto na linha no celular) abre os detalhes: hora (fuso local e UTC), nível, origem e todos os campos, com opção de copiar a mensagem, o registro completo, o JSON ou um campo específico, além de mostrar 20 entradas antes e depois (mantendo só o escopo do objeto, afrouxando palavras-chave e nível, com opção de ver só as que correspondem aos filtros atuais e continuar paginando). Registros com ID de correlação têm "Ver registros relacionados", que lista entre módulos os logs de acesso, erros de backend, bloqueios do WAF e registros da proteção contra intrusão da mesma requisição web, ou a mesma execução de tarefa agendada, emissão de certificado e a notificação que ela disparou;
- Shift ou Ctrl/Cmd clicado (toque longo no celular) seleciona vários itens, permitindo copiar a seleção, copiar com 5 linhas de contexto acima e abaixo, ou "Copiar ocultando dados": o servidor substitui IP, domínio, usuário, caminho, parâmetros de URL, credenciais, Cookie e Authorization conforme as regras do pacote de diagnóstico, usando o mesmo código para valores iguais no mesmo lote; o que aparece na prévia é o que é copiado;
- "Consultas salvas" ficam neste navegador por conta; por padrão só módulo, nível, intervalo de tempo e código de status são salvos, e marcar a opção salva também palavra-chave, IP e as demais condições completas. "Copiar link da consulta" leva só esses campos seguros;
- No desktop, a parte superior tem atalhos para "Sistema" e os módulos vistos recentemente, além de um seletor pesquisável agrupado como a navegação, listando só módulos disponíveis. Trocar de módulo mantém horário, palavra-chave, IP e nível; condições que o novo módulo não aceita são removidas com um aviso, e voltar ao módulo anterior preserva o resultado e a posição de rolagem. "Multimódulo" combina vários módulos na mesma linha do tempo (cada entrada mostra o módulo, e clicar na etiqueta volta para aquele módulo); "Visão geral de anomalias" resume os logs recentes que correspondem aos filtros atuais: distribuição por nível, distribuição no tempo, ranking de origens e erros frequentes, indicando o escopo da contagem e se foi truncada;
- O "Mais → Logs" de cada objeto dos módulos (regra, tarefa, instância, certificado, listener etc.) abre diretamente os logs daquele objeto: logs novos são associados por um ID estável, continuando encontráveis depois de renomear; logs mais antigos são associados pelo nome, com aviso. No cartão do certificado, "Última emissão" lista pelo ID de execução a emissão, o salvamento e cada destino de implantação, marcando separadamente emissões bem-sucedidas e implantações com falha; o registro de execução das tarefas agendadas mostra "Logs desta execução"; os registros de entrega de notificação mostram a tarefa ou requisição que a disparou, além de novas tentativas, fila e reenvio.

### Exportar {#log-export}

"Mais → Exportar…" na área de logs permite escolher o escopo: todo o histórico que corresponde aos filtros atuais (incluindo arquivos de log e arquivos compactados, respeitando o limite de visualização, gerado em streaming pelo servidor da mais antiga para a mais recente), as entradas exibidas no momento, ou as entradas selecionadas (com a opção de incluir 5 linhas de contexto acima e abaixo). O formato pode ser TXT, CSV ou JSON Lines, com a opção "Exportação ocultando dados" (mesmas regras de "Copiar ocultando dados"), e o nome do arquivo contém o módulo e o horário:

- CSV (planilha): UTF-8 com BOM, abre direto no Excel; as colunas são hora, nível, origem, mensagem e campos como IP, domínio, site e código de status; células que começam com `=`, `+`, `-` ou `@` recebem um apóstrofo na frente, para que a planilha nunca execute como fórmula caminhos enviados por visitantes;
- JSON Lines: uma entrada por linha, com os mesmos campos da API de logs;
- As mensagens são exportadas no idioma da interface; contas somente leitura e tokens de API só com permissão de leitura também podem exportar, e senhas e tokens em endereços ficam ocultos como na visualização;
- TXT: uma linha por registro completo (hora com fuso horário, nível, origem, mensagem e campos), com as quebras de linha da mensagem escapadas;
- Na visualização entre módulos, dá para exportar os logs combinados dos módulos selecionados (com uma coluna a mais para o módulo, até 200 mil entradas);
- A API é `GET /api/logs/export` e `GET /api/<módulo>/logs/export`, com `format` igual a `txt`, `csv` ou `jsonl`, `redact=share` para a exportação ocultando dados, e os demais parâmetros de filtro iguais aos da visualização de logs; a exportação entre módulos é `GET /api/logs/multi/export`; a API da lista de origens é `GET /api/logs/sources` e `GET /api/<módulo>/logs/sources`.

## Estatísticas de tráfego das interfaces {#net-traffic}

O cartão Rede da visão geral tem o botão Estatísticas de tráfego, que mostra o tráfego das interfaces por dia ou por hora:

- A cada minuto o Gately lê os bytes recebidos e enviados acumulados das interfaces exibidas na visão geral, soma-os por hora e os acrescenta a `nettraffic.jsonl` no diretório de configuração (gravado a cada 10 minutos e ao sair). Interfaces virtuais como docker e veth ficam ocultas como na visão geral, e todo o tráfego é contado, inclusive o que não passa pelo proxy do Gately;
- Por padrão são mostrados os últimos 30 dias, uma barra por dia (7 a 365 dias à escolha). Clique em um dia, ou escolha um dia no campo de data, para ver o tráfego por hora; com mais de uma interface, é possível ver apenas uma;
- Dias e horas seguem o fuso horário atual do servidor. Após reiniciar o sistema, os contadores recomeçam em 0 e o novo valor é contado como está; o tráfego enquanto o Gately não está em execução não é recuperado; se o sistema não puder ler os contadores (por exemplo macOS), a janela avisa;
- Os registros ficam 90 dias por padrão e ocupam muito pouco (cerca de 100 bytes por hora por interface). O interruptor de estatísticas de tráfego e a retenção (até 365 dias) ficam na parte inferior da janela "Estatísticas de tráfego" da visão geral (somente administradores); desativado, nada novo é registrado e os registros existentes são mantidos, e a janela tem o botão Limpar registros;
- A API é `GET /api/system/nettraffic` (parâmetros `days`, `date` e `nic`); para limpar, use `DELETE /api/system/nettraffic`. Veja a [referência da API](/pt-BR/docs/reference/api-reference).

## Confirmação após salvar e reversão automática {#confirm}

Ao administrar o Gately remotamente por um domínio, alterar o encaminhamento de portas, o roteamento por protocolo, o serviço web ou as configurações globais pode cortar o próprio caminho usado pela interface de administração. Por isso, depois de salvar essas configurações, a interface verifica por uma conexão recém-aberta se ainda alcança o Gately:

- se o acesso funcionar, a confirmação acontece em segundo plano, sem interromper;
- se não for possível confirmar, aparece uma caixa de diálogo com contagem regressiva que confirma sozinha quando o acesso voltar; "Reverter agora" aparece enquanto o Gately ainda estiver acessível, senão esse pedido também não chega, então espere a contagem ou execute `gately rollback -pending` no servidor;
- se ainda não houver confirmação quando o tempo acabar, o Gately reinicia e restaura a configuração anterior na inicialização. A versão alterada fica no [Histórico de configuração](/pt-BR/docs/guide/audit). A página recarrega quando o Gately volta e informa quais alterações foram revertidas.

A confirmação usa um WebSocket: o navegador sempre abre uma conexão nova para ele, que passa pelo encaminhamento e pelas escutas alterados. Conexões persistentes abertas antes da alteração continuam chegando ao destino antigo após uma atualização a quente e não provam nada sobre a nova configuração.

Quando o WebSocket da confirmação não consegue abrir, a página envia uma requisição comum para verificar se o Gately está acessível. Se estiver, apenas a nova conexão WebSocket falhou, e a janela indica que um proxy ou CDN na frente, as configurações de proxy do navegador ou extensões podem estar bloqueando WebSockets (exceto quando a alteração envolve certificados, versões de TLS ou portas, que por si só podem fazer novas conexões falharem). Nesse caso, "Manter" mostra uma dica correspondente.

Configurações que só valem após reiniciar (endereços de escuta da interface, módulos ativados) são registradas quando você reinicia pela interface de administração, e o prazo começa após o reinício. Se o Gately iniciar 3 vezes seguidas sem confirmação (por exemplo, a nova configuração o impede de funcionar), a alteração também é revertida. Se você abrir a interface em um endereço novo com uma alteração pendente, uma caixa de diálogo pergunta se deseja "Manter alterações" ou "Reverter agora".

O prazo é ajustado em "Configurações → Acesso administrativo → Listener do console → Confirmar após salvar" (30–600 segundos, 90 por padrão) e a função pode ser desativada. Ela vale apenas para o que é salvo pela interface de administração; alterações feitas com tokens de API e scripts não são afetadas. A API é `GET /api/system/confirm`.

### Aviso antes de salvar: caminho de acesso atual {#access-path}

O Gately sabe por quais dos seus próprios encaminhamentos passa a sua conexão com a interface de administração: o encaminhamento de portas e o roteamento por protocolo registram um salto ao se conectar a um destino nesta máquina, e o serviço web adiciona informações de caminho assinadas ao fazer proxy para a interface (não podem ser forjadas de fora). O cartão "Caminho de acesso atual", no topo de "Configurações → Acesso administrativo", mostra o caminho, por exemplo `Visitante → Roteamento por protocolo "vps-443" → Serviço web "main" › site "admin.example.com" → Interface de administração`. Programas desta máquina, como frp ou Cloudflare Tunnel, aparecem como "Esta máquina".

Antes de salvar, a interface pergunta ao servidor se a alteração afeta esse caminho. Se afetar, uma caixa de diálogo explica o motivo e destaca o salto afetado; você pode cancelar ou "Salvar mesmo assim":

- alterar configurações de encaminhamento de uma regra, listener ou site do caminho (mudar só nome, grupo ou observação não conta), desativá-lo ou excluí-lo, ou mover o site para outro listener;
- desligar um módulo do caminho (o interruptor geral dele ou a configuração "Módulos");
- alterar o endereço de escuta da interface que você está usando;
- ativar "Somente LAN" conectando de fora, ou "Forçar HTTPS" usando HTTP.

Além do aviso, a confirmação e a reversão automática acima continuam valendo, então caminhos que o Gately não enxerga (por exemplo, outro proxy reverso na frente) também ficam protegidos. A API é `GET /api/system/access-path` e `POST /api/system/access-path/check`.

### Alterações em lote: várias mudanças que só funcionam juntas {#changeset}

Algumas alterações só funcionam juntas, por exemplo mudar para 18081 a porta para a qual o roteamento por protocolo envia ao serviço web e depois mover o listener do serviço web para 18081. Se você salvar só a primeira, o acesso atual cai e não dá mais para fazer a segunda. Use as alterações em lote:

1. No aviso antes de salvar, escolha "Deixar em espera e aplicar junto", ou clique em "Iniciar alterações em lote" no cartão "Caminho de acesso atual" em "Configurações → Acesso administrativo";
2. A partir daí, o que for salvo em encaminhamento de portas, roteamento por protocolo e serviço web só atualiza a configuração: as páginas mostram os valores novos, mas as regras e listeners em execução não mudam e o caminho de acesso atual continua funcionando. Um banner no topo da página lista as regras e listeners em espera, e enquanto isso não aparecem avisos antes de salvar;
3. Ao terminar, clique em "Aplicar tudo" no banner: as alterações em espera são aplicadas de uma vez na ordem em que foram salvas e confirmadas por uma nova conexão como um salvamento individual; se não for possível confirmar, todo o lote volta à configuração de antes do início;
4. Para desistir, clique em "Descartar alterações": o Gately restaura a configuração de antes do lote e reinicia.

Antes de "Aplicar tudo", o Gately verifica se os endereços de escuta das regras e listeners em espera podem ser usados nesta máquina e, se não puderem, lista-os com o motivo do sistema para você decidir; o aviso antes de salvar também aponta um novo endereço de escuta inutilizável. Se a alteração não puder ser confirmada ou tiver sido revertida, a caixa de diálogo e o aviso de reversão listam os erros informados pelos módulos nesse meio-tempo, como um listener que não inicia. Observe que o macOS só configura 127.0.0.1 por padrão; para usar 127.0.0.2 ou outro endereço de loopback, execute antes `sudo ifconfig lo0 alias 127.0.0.2`. No Linux toda a faixa 127.0.0.0/8 funciona diretamente.

As configurações globais não fazem parte do lote e continuam valendo na hora. Se o Gately reiniciar durante um lote, ele inicia com a configuração nova e aguarda a confirmação como em um salvamento individual. A API é `POST /api/system/changeset/begin`, `/apply` e `/discard`.

### Reversão pela linha de comando {#rollback-cli}

Se a interface de administração já estiver inacessível, execute `gately rollback` no servidor (Docker: `docker exec -it gately gately rollback`). Ele lista a alteração pendente e os salvamentos recentes e deixa você escolher um pelo número para desfazer, ou usar opções:

| Comando | Efeito |
| --- | --- |
| `gately rollback -list` | Apenas lista, sem alterar nada |
| `gately rollback -last` | Desfaz o salvamento mais recente: volta essa configuração ao conteúdo anterior |
| `gately rollback -pending` | Reverte agora a alteração de configuração pendente |
| `gately rollback -config portforward -version <versão>` | Restaura uma configuração para uma versão do histórico (veja `-list`) |

Confirme digitando `yes`; em scripts, adicione `-y`. Se o Gately estiver em execução, ele faz a reversão e reinicia; caso contrário, os arquivos de configuração são reescritos diretamente e valem na próxima inicialização. O conteúdo anterior também fica no [Histórico de configuração](/pt-BR/docs/guide/audit), então a própria reversão pode ser desfeita. Use `-c` se o diretório de configuração não estiver no local padrão.

## Backup e restauração

Em "Configurações" você encontra o backup e a restauração da configuração, que também é o ponto de entrada para importar configurações do Lucky.

Ao restaurar, você pode marcar "Manter a conta de administrador atual" (parâmetro de API `keepAccount=1`): o `account.json`, o `tokens.json` e o login de terceiros das configurações do sistema do backup são ignorados; a conta, a senha, a verificação em duas etapas, os usuários somente leitura, os tokens de API e o login de terceiros na interface de administração atuais permanecem inalterados, e as demais configurações vêm do backup, e um backup sem `account.json` também pode ser restaurado, o que serve para trazer a configuração de outra instância. A restauração é recusada enquanto a senha padrão estiver em uso; altere a senha antes.
