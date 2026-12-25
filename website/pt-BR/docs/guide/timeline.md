# Linha do tempo de falhas e instâncias salvas

## Linha do tempo de falhas {#timeline}

Quando algo falha, a primeira pergunta é o que aconteceu antes com aquele objeto. A linha do tempo de falhas reúne as fontes abaixo em um único registro cronológico por objeto. Ela fica na barra lateral, "Monitoramento e diagnóstico → Logs", aba "Linha do tempo de falhas" (rota `/logs/timeline`):

| Fonte | Conteúdo |
| --- | --- |
| Alterações de configuração | O objeto, a ação (criado, modificado, excluído, ativado, desativado) e os nomes dos campos alterados |
| Eventos de alerta | Eventos publicados pelos módulos, como alertas de desempenho, falhas de certificado e DDNS, bloqueios da proteção contra intrusões |
| Auditoria | Logins, alterações e acessos sensíveis, veja [Auditoria e histórico de configuração](/pt-BR/docs/guide/audit) |
| Logs de execução | Com um módulo selecionado, o log de execução daquele módulo; sem módulo selecionado, combinado entre todos os módulos acessíveis |
| Monitoramento de disponibilidade | Quedas e recuperações de monitores, veja [Monitoramento de disponibilidade](/pt-BR/docs/modules/uptime) |

### Identificação dos objetos

Os objetos são identificados por um caminho "nome da lista/chave estável". Por exemplo, um site sob um listener do serviço web é `listeners/<chave do listener>/sites/<chave do site>`. Sites com o mesmo nome em dois listeners continuam distinguíveis: a interface mostra o nome superior e o ID. Objetos excluídos ainda podem ser selecionados para consultar o histórico.

### O que é registrado

- Uma alteração de configuração guarda apenas o objeto, a ação e os nomes dos campos modificados, nunca os valores; por isso senhas e tokens não entram na linha do tempo;
- Campos de eventos que parecem credenciais são removidos;
- Eventos de alta frequência, como bloqueios do WAF, são registrados no máximo 30 vezes por tipo e por minuto; o excedente apenas é contado.

Os horários aparecem no fuso horário da instância, que a página informa.

### Como os logs de execução são combinados

Por padrão, os logs de execução trazem só avisos e acima; é possível mudar explicitamente nos filtros para "informação e acima" ou "depuração e acima". Com um módulo selecionado, cada um traz no máximo 200 entradas; sem módulo selecionado, cada módulo com permissão de leitura traz no máximo 50 entradas; acima da linha do tempo aparece quantos módulos foram consultados, o nível mínimo, o limite por módulo e se o limite foi atingido, para não confundir um resultado vazio com ausência de problemas. Listeners e sites do serviço web são associados exatamente pelo listener; os demais objetos são associados por um ID estável presente no log, e logs mais antigos sem esse ID são associados pelo nome de origem, com aviso na interface. Cada log de execução, alteração e evento tem um botão "Logs ao redor" que abre o log original daquele módulo nos 2 minutos antes e depois (horário absoluto, no mesmo fuso desta página); alterações de configuração também têm "Versão de configuração correspondente", que leva ao histórico de configuração já na versão mais próxima. Os logs de auditoria e de execução são combinados no momento da consulta e não são armazenados duas vezes.

### Permissões

| Identidade | Conteúdo visível |
| --- | --- |
| Administrador | Tudo, incluindo registros de auditoria e o operador e o IP de origem das alterações |
| Conta somente leitura | Alterações e eventos, sem registros de auditoria nem operadores |
| Token de API | Exige `logs:read` e vê apenas os módulos que pode ler |

Falhas de login na administração, bloqueios e outros eventos de autenticação trazem o IP de origem e o nome de usuário tentado, por isso só administradores os veem; falhas de login nos serviços de arquivos (WebDAV, FTP, SMB) pertencem aos usuários compartilhados e seguem a permissão de leitura deles.

### Retenção

Os registros de alterações e eventos ficam em `timeline/` dentro do diretório de configuração, divididos por dia, por no máximo 30 dias e 32 MiB no total.

### Endpoints

| Endpoint | Descrição |
| --- | --- |
| `GET /api/logs/timeline` | Consulta a linha do tempo de um objeto |
| `GET /api/logs/timeline/objects` | Lista os objetos selecionáveis |

## Instâncias salvas {#instances}

Ao gerenciar várias instâncias do Gately, "Monitoramento e diagnóstico → Instâncias salvas" (rota `/instances`) guarda os endereços de administração delas com apelido, grupo e observação. Pesquise e pressione Enter para abrir uma em uma nova aba.

- Por padrão, somente o endereço e o apelido são guardados. Ao vincular o estado, também é guardado um token somente leitura, que nenhum endpoint retorna;
- O endereço deve ser http ou https e não pode conter usuário, senha nem parâmetros de consulta, o que evita guardar tokens na configuração;
- Os dados ficam no arquivo de configuração local `instances.json`, até 100 entradas;
- Contas somente leitura e tokens de leitura veem apenas o esquema e o host de cada endereço; o caminho (que pode ser a entrada segura da outra instância) é substituído por uma máscara;
- Endpoint: `GET/PUT /api/instances`, `GET /api/instances/status`, `PUT/DELETE /api/instances/{key}/binding`.

### Resumo de estado {#instance-status}

Com um token somente leitura vinculado, o cartão mostra CPU, memória, disco, taxas de rede, versão, módulos com erros e se o EasyTier e o Tailscale estão em execução, com a quantidade de nós.

1. Na página "Tokens de API" da outra instância, crie um token com permissão de leitura de "Estado do sistema". Para ver as redes mesh, adicione leitura do EasyTier e do Tailscale.
2. Nesta máquina, clique em "Vincular estado" no cartão e informe o token. Tokens com permissão de gravação são recusados.

- A conexão é unidirecional: esta máquina lê a cada 10 segundos enquanto a página está aberta, e a outra instância não guarda o endereço nem as credenciais dela;
- Recomenda-se um endereço dentro de uma rede mesh, como Tailscale ou EasyTier. Endereços públicos exigem confirmação e HTTPS com certificado válido; a verificação só pode ser ignorada em endereços privados;
- Proxies do sistema não são usados e redirecionamentos não são seguidos, portanto o token só vai para o endereço vinculado. Mudar o esquema, o host ou a porta desfaz o vínculo;
- O token fica em texto simples em `instances.json` e entra nos backups de configuração. Exclua-o na outra instância quando não for mais necessário;
- O vínculo unidirecional não altera o alcance da rede. Continue usando ACLs do Tailscale ou um firewall para impedir que servidores públicos acessem dispositivos internos;
- Versões antigas não conseguem listar as permissões do token; após vincular, você será orientado a conferi-las;
- A página apenas lê o estado e não oferece operações remotas. Para alertas de indisponibilidade, adicione o endereço da outra instância ao monitoramento de disponibilidade.
