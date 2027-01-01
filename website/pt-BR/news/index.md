---
title: Changelog
description: Anúncios e notas de cada versão do Gately.
---

# Changelog

Abaixo estão os anúncios das versões principais. Veja as [GitHub Releases](https://github.com/wangwanjie/gately/releases) para as mudanças completas e os downloads de cada versão.

## [v0.8.4](/pt-BR/news/v0.8.4)

2 de janeiro de 2027 · Usuários compartilhados podem entrar somente com Passkey; as definições de Tailscale Services são criadas, atualizadas e excluídas automaticamente; os logs de acesso podem registrar cabeçalhos extras; a topologia de rede agrupa domínios iguais em várias portas; certificados ganham um nome de exibição livre; um cliente SMB desconectado não prende mais arquivos; corrigido: tokens de API podiam sondar a rede interna pelo monitoramento de disponibilidade.

## [v0.8.3](/pt-BR/news/v0.8.3)

31 de dezembro de 2026 · Corrige duas vulnerabilidades de gravidade alta (falsificação de identidade no login com GitHub e desvio da autenticação de sites por variantes de caminho), atualize o quanto antes; limites de taxa por caminho, filtro ASN e pré-filtro de requisições para os sites; regras de caminho podem servir um painel de navegação, um redirecionamento ou arquivos estáticos; o Tailscale Services dá a cada aplicativo um nome próprio; os logs de execução podem ser encaminhados ao syslog; certificados curinga com DuckDNS; atualizações em lote do Docker baixam em paralelo e mostram cada contêiner; o motor do WAF foi atualizado para o coraza 3.9.0.

## [v0.8.2](/pt-BR/news/v0.8.2)

26 de dezembro de 2026 · Os planos de manutenção mostram uma página de manutenção durante paradas programadas; as regras de caminho podem recusar um caminho; as instâncias favoritas resumem o estado de várias máquinas por meio de tokens somente leitura; a verificação de atualizações do Docker não baixa mais imagens; a verificação em dois fatores pode confiar em um dispositivo; um canal de aplicativo próprio do Feishu e nomes de domínio na lista de permissões da prevenção de intrusões.

## [v0.8.1](/pt-BR/news/v0.8.1)

24 de dezembro de 2026 · O serviço Web ganha um filtro de países no listener, que fecha as conexões antes do handshake TLS; sites de arquivos estáticos aceitam backends por caminho; as credenciais DNS são salvas uma vez e reutilizadas em DDNS, certificados e site rápido; a topologia une backends idênticos; o callback do login de terceiros não é mais solicitado duas vezes.

## [v0.8.0](/pt-BR/news/v0.8.0)

23 de dezembro de 2026 · Logs de execução totalmente renovados: contexto, visualização e exportação entre módulos, compartilhamento com dados ocultos, depuração temporária e logs por objeto; Docker e o terminal Web redesenhados, com entrada mais confiável no celular; interface de administração refinada, com menos memória e um binário menor.

## [v0.7.9](/pt-BR/news/v0.7.9)

20 de dezembro de 2026 · Novo módulo de monitoramento de disponibilidade e linha do tempo de falhas; o diagnóstico do site verifica domínio, certificado, backends e autenticação com um clique; teste de rota de requisições; referências e impacto listados antes de excluir, desativar ou restaurar a configuração; os diálogos de edição evitam perder alterações e contas somente leitura podem ver toda a configuração; listas no celular, ações em lote e pesquisa global mais práticas.

## [v0.7.8](/pt-BR/news/v0.7.8)

19 de dezembro de 2026 · Módulo de rede WireGuard embutido; o DDNS pode definir o estado do proxy do Cloudflare registro a registro; novo canal de notificação WPush; abertura automática no firewall do sistema do fnOS; o GeoIP mostra nomes em chinês de províncias e cidades; administradores que entram ignorando a autenticação com sessão de administração são tratados como usuários autenticados; os usuários de autenticação viram uma aba da página de serviços Web, e as tarefas do Docker voltam a poder ser interrompidas.

## [v0.7.7](/pt-BR/news/v0.7.7)

14 de dezembro de 2026 · As instâncias do Tailscale podem gerenciar regras de Serve / Funnel; o DDNS pode obter o endereço IPv6 de um dispositivo da LAN nas concessões DHCPv6 no OpenWrt; o serviço Web ganha faixas de LAN globais; o Wake-on-LAN passa a aceitar verificação de disponibilidade por ICMP; as páginas de Docker e armazenamento ficam mais práticas; corrige problemas de segurança como o número ilimitado de sessões UDP do STUN, além da falha do nft no Docker 29, callbacks duplicados do login de terceiros e mais.

## [v0.7.6](/pt-BR/news/v0.7.6)

9 de dezembro de 2026 · Novo endpoint de verificação de integridade e guia de alta disponibilidade ativo-passivo; EasyTier e Tailscale abrem o firewall automaticamente, com suporte a firewalld; WebDAV, FTP e links do painel de navegação podem ser descobertos na rede local; o frp mostra o estado de proxies e conexões; webhooks e scripts podem ser testados antes de salvar; a pontuação de segurança permite ignorar lembretes de reforço; corrige alarmes falsos da autoverificação de DDNS com curinga, X-Forwarded-Port atrás de várias camadas de proxy reverso e mais.

## [v0.7.5](/pt-BR/news/v0.7.5)

7 de dezembro de 2026 · Novas formas de instalação com Homebrew e apt (Debian / Ubuntu); a interface de administração pode ser instalada como aplicativo (PWA); frp, File Browser, ntfy e cloudflared aceitam configuração adicional; projetos do Docker Compose podem usar um diretório próprio; o painel de navegação ganha opções de exibição para visitantes e mecanismos de busca visíveis após o login; as notificações por e-mail aceitam um nome de remetente; corrige o WAF drop que retornava 200, o aplicativo exibido como parado após reiniciar o fnOS e mais.

## [v0.7.4](/pt-BR/news/v0.7.4)

4 de dezembro de 2026 · Novas montagens rclone que montam um disco WebDAV como disco local; o serviço Web ganha SNI criptografado (ECH) e fallback para aplicativo de página única; o roteamento por protocolo pode rotear por cabeçalho de requisição e entregar conexões direto a um ouvinte web local; o redirecionamento de portas e o roteamento por protocolo podem conectar aos destinos por meio de um proxy; certificados podem ser obtidos periodicamente de uma URL upstream; criptografia de notificações do Bark; o login OIDC permite escolher o campo de identidade; corrige a caixa de progresso da atualização online que ficava travada.

## [v0.7.2](/pt-BR/news/v0.7.2)

3 de dezembro de 2026 · Hospedagem do serviço push ntfy; nome de servidor global e nomes de arquivo de backup com identificador do servidor, para que vários servidores compartilhem um diretório de backup; implantação de certificados em pontos de montagem de armazenamento; proxy de rede do Docker; preferências de tema sincronizadas entre computador e celular; o painel de navegação pode ser adicionado à tela inicial do celular; pacotes do OpenWrt atualizam online; corrige o 403 da interface de administração após importar um backup do Lucky.

## [v0.7.0](/pt-BR/news/v0.7.0)

1 de dezembro de 2026 · A barra lateral da interface de administração foi reagrupada por finalidade e ganhou uma página de Diagnóstico; estatísticas de tráfego das placas de rede na visão geral; proxy de saída para sites web, robots.txt e favicon próprios por site, variáveis em texto fixo e cabeçalhos de requisição; backup por e-mail; banner de progresso de atualizações do Docker e uso de disco refeito; webhooks STUN global e próprio valem ao mesmo tempo; chave de aviso de falha por tarefa agendada; a busca global leva direto às configurações.

## [v0.6.9](/pt-BR/news/v0.6.9)

29 de novembro de 2026 · Os usuários dos serviços de arquivos ganham observação, chave de ativação e escolha de diretório a partir dos pontos de montagem de armazenamento; as tarefas agendadas repetem em caso de falha e notificam se ainda falharem; as regras de caminho podem definir h2c separadamente; chaves de criptografia e compressão do frpc; os sites podem encaminhar os cookies de administração e os proxies confiáveis podem ser tratados como HTTPS; corrige o registro AAAA do dynv6 que não atualizava, o erro ao salvar o WAF no Windows, o login via FN Connect no fnOS e mais.

## [v0.6.8.8](/pt-BR/news/v0.6.8.8)

25 de novembro de 2026 · Os domínios de site aceitam curinga em qualquer segmento (audiobook.*); os grupos do painel de navegação podem ficar visíveis após login e ser renomeados, e os ícones de link ganham Sites de ícones e Remover margens; a visão geral pode consultar o IP público; upload e download seguem em todo lugar o ponto de vista do Gately; corrige o proxy reverso que perdia parâmetros de consulta com ponto e vírgula e o backend que redirecionava para http sob HTTPS.

## [v0.6.8.6](/pt-BR/news/v0.6.8.6)

23 de novembro de 2026 · A topologia de rede mostra as taxas de upload com período de média selecionável; as notificações SMTP podem ignorar a verificação do certificado; a visão geral do Windows mostra as informações completas de recursos; corrige a contagem na visão geral dos contêineres Docker com verificação de saúde falhando e o sentido da seta de recolhimento da topologia.

## [v0.6.8.5](/pt-BR/news/v0.6.8.5)

23 de novembro de 2026 · Localização dos IPs de visitantes, bancos GeoIP em .mmdb.gz e .tar.gz, vários domínios de login único, 9 estilos integrados para as páginas de login da autenticação Web; corrige o salvamento recusado por HTTP no gateway fnOS e o painel de tarefas do Docker que cobria botões.

## [v0.6.8.4](/pt-BR/news/v0.6.8.4)

19 de novembro de 2026 · Correção de segurança: as chaves dos canais de notificação podiam aparecer nos erros de entrega; alterações em redirecionamento de portas, roteamento por protocolo, serviços Web e configurações globais só permanecem quando uma nova conexão as confirma e, caso contrário, são revertidas automaticamente; notificações com falha são repetidas e reenviadas quando o canal se recupera; os certificados podem usar o certificado do sistema fnOS; as configurações do sistema mostram o uso de armazenamento; corrige as portas armadilha da prevenção de intrusão que ocupavam a porta de administração e faziam o Gately encerrar ao reiniciar.

## [v0.6.8.2](/pt-BR/news/v0.6.8.2)

18 de novembro de 2026 · O port knocking aceita uma chave por pessoa; o encaminhamento de portas e o roteamento por protocolo podem isentar origens do limite por origem; ao fazer proxy para outro Gately, os cookies de login e de entrada segura do próprio backend deixam de ser removidos, o que também corrige o 421 da v0.6.8.1 atrás de um proxy reverso; os painéis de navegação são ordenados por arrastar e soltar e aceitam grupos; os proxies reversos compartilham o pool de conexões do backend e, com mil sites, a memória cai pela metade.

## [v0.6.8.1](/pt-BR/news/v0.6.8.1)

17 de novembro de 2026 · Corrige o erro de formato de siteCerts ao adicionar ou editar um site na v0.6.8; quando um certificado curinga cobre vários domínios que o roteamento por protocolo envia a Gately diferentes, o «Site não encontrado» causado pela reutilização de conexão do navegador passa a retornar 421 para que o navegador se reconecte; o painel de navegação ganha os tamanhos de link 1×1 / 1×2 / 2×2, abertura direta de links com vários endereços, obtenção de ícones de link e interruptores de página.

## [v0.6.8](/pt-BR/news/v0.6.8)

17 de novembro de 2026 · Correções de segurança (tokens de escrita que liam o diretório de configuração, redirecionamento do login de terceiros nos sites, falha do SMB antes da autenticação e mais) e assinatura das versões; busca global, guia de primeiro uso e assistente rápido de sites com a barra lateral reduzida a 27 itens; importação do Nginx Proxy Manager e do Sun-Panel; layout do painel de navegação e seletor de endereços; prevenção de intrusão, limite de conexões no redirecionamento de portas, KCP/QUIC no frps, consultas DNS em paralelo e nível de log.

## [v0.6.6.6](/pt-BR/news/v0.6.6.6)

15 de novembro de 2026 · O painel de navegação ganha mecanismos de busca, links visíveis apenas após o login, imagem de fundo e mais; o DNS dinâmico adiciona 16 provedores de DNS e melhora o TTL e o estado do proxy da Cloudflare; as origens confiáveis impedem que a detecção de varredura bana o frpc; a dispensa de autenticação com sessão de administração é iniciada pelo administrador; correções no cache de respostas.

## [v0.6.6.4](/pt-BR/news/v0.6.6.4)

14 de novembro de 2026 · Login na administração reforçado com pontuação de segurança; lista de bloqueio prioritário no controle de acesso por IP; admissão por batida e liberação após login, dispensa de autenticação com sessão de administração, Passkeys para usuários compartilhados e backends HTTP/2 sem criptografia nos sites Web; motivos de banimento incluem a porta atingida.

## [v0.6.6.2](/pt-BR/news/v0.6.6.2)

14 de novembro de 2026 · Gerenciamento da rede EasyTier; a prevenção de intrusão ganha a regra de falhas de handshake TLS e a detecção de varredura de portas reconhece as portas abertas de cada módulo; aviso de login de um novo endereço.

## [v0.6.6](/pt-BR/news/v0.6.6)

12 de novembro de 2026 · Reforço de segurança: corrigidos os cabeçalhos de origem forjados e as tentativas de login ilimitadas nos serviços de arquivos; revogação de sessões no servidor com saída de todos os dispositivos; limites para requisições de saída; backends por caminho podem remover o prefixo do caminho; porta de origem do visitante enviada ao backend; a restauração pode manter a conta de administrador atual; marca de autenticação para Gately em duas camadas.

## [v0.6.5.5](/pt-BR/news/v0.6.5.5)

11 de novembro de 2026 · Port Knocking; desligamento remoto do Wake-on-LAN por agente e por requisição HTTP; confiar em usuários autenticados no serviço Web; distribuição por usuário para mais tipos de site; requisições de administradores pulam o WAF do site; o apk do OpenWrt não substitui mais o programa por um de outra arquitetura.

## [v0.6.5.4](/pt-BR/news/v0.6.5.4)

11 de novembro de 2026 · Desligamento remoto e controle por voz Bemfa no Wake-on-LAN; porta HTTP adicional nos listeners do serviço Web; temas dos painéis de navegação.

## [v0.6.5.3](/pt-BR/news/v0.6.5.3)

10 de novembro de 2026 · Correção de segurança (cache de respostas); painéis de navegação; auditoria de visitantes; replay da topologia de rede; regras de cache por caminho; o terminal Web confere as impressões digitais do host por tipo de chave; altura ajustável do painel de logs.

## [v0.6.5.2](/pt-BR/news/v0.6.5.2)

8 de novembro de 2026 · Prevenção de intrusão e abertura automática do firewall no Synology DSM e em outros kernels sem nf_tables; curingas no primeiro rótulo dos sites; a autenticação encaminhada segue redirecionamentos 401; corrige um encerramento com requisições HTTP/2.

## [v0.6.5.1](/pt-BR/news/v0.6.5.1)

7 de novembro de 2026 · Inicialização automática com gately service; listas longas paginadas; adição em lote de registros DDNS; crash.log; binários de macOS assinados e notarizados.

## [v0.6.5](/pt-BR/news/v0.6.5)

6 de novembro de 2026 · Tempos limite do backend e do visitante com nova tentativa automática para sites de proxy reverso; passar a identidade aos backends; liberação automática do firewall para listeners e regras de encaminhamento; arquivos diários e exportação dos logs de acesso; modo estrito IPv6 na Prevenção de intrusão; recursos dos processos gerenciados.

## [v0.6.4.1](/pt-BR/news/v0.6.4.1)

4 de novembro de 2026 · Várias instâncias do Tailscale e do NetBird; notificações com o nome do servidor; rotas do roteamento por protocolo podem ser desativadas; corrige a sincronização e a validação de certificados do DNSPod e o IP público após o fim do ipw.cn.

## [v0.6.4](/pt-BR/news/v0.6.4)

3 de novembro de 2026 · Builds personalizados: no build.gately.cn você marca só os módulos e idiomas de interface de que precisa e gera online pacotes e imagens Docker menores; o console de administração pode ocultar os sinais que o denunciam em acessos não autorizados; sites Web podem escolher entre 10 estilos de página de erro ou uma página personalizada, e substituir as páginas de erro do backend.

## [v0.6.3.5](/pt-BR/news/v0.6.3.5)

3 de novembro de 2026 · Nova rede com NetBird; verificação automática de novas versões e alertas de segurança, com aviso; qualquer item das listas pode ser copiado; sites Web podem mudar de listener; cabeçalhos de página e barras de ferramentas das listas continuam visíveis ao rolar; notificações, Webhooks e listas de IP podem usar proxy; tarefas do Docker em segundo plano podem ser interrompidas; inclui correções de segurança, a atualização é recomendada.

## [v0.6.3](/pt-BR/news/v0.6.3)

2 de novembro de 2026 · Novo monitoramento de desempenho (tendências, tempo até o primeiro byte e alertas por limite); o WAF pode usar um mecanismo de detecção SafeLine próprio; listas e sites dos Serviços Web aceitam operações em lote; regras STUN podem liberar automaticamente portas no firewall desta máquina; corrige falhas de emissão DNS-01 causadas por CNAMEs curinga; os logs dos Serviços Web podem ocultar origens banidas e as requisições do próprio painel.

## [v0.6.2.3](/pt-BR/news/v0.6.2.3)

2 de novembro de 2026 · A topologia de rede ganha página própria com sete layouts, zoom e modo de janela inteira, e categorias de ocultação à escolha; a página inicial e os README mostram capturas em cada idioma, com um vídeo de apresentação de 2 minutos.

## [v0.6.2.2](/pt-BR/news/v0.6.2.2)

1 de novembro de 2026 · Os Serviços Web ganham uma visão de topologia, podem obter o IP real do visitante de proxies confiáveis e mostram as conexões ao vivo de cada site, com opções de fechar e banir; Redirecionamento de portas, Roteamento por protocolo, STUN e frps ganham listas de permissões e de bloqueio por IP de origem; o DNS dinâmico grava os comentários no provedor e pode excluir registros lá; o Gately pode atualizar o próprio contêiner pela página Docker; o Terminal Web permite seleção com toque longo no celular.

## [v0.6.2](/pt-BR/news/v0.6.2)

31 de outubro de 2026 · O novo módulo Roteamento por protocolo permite que HTTPS, SSH, RDP, OpenVPN e outros compartilhem uma única porta; todas as listas longas podem ser agrupadas e ordenadas; o DNS dinâmico pode usar endereços públicos do STUN; o STUN funciona atrás de vários NATs; várias melhorias de segurança.

## [v0.6.1.1](/pt-BR/news/v0.6.1.1)

30 de outubro de 2026 · A prevenção de intrusão bloqueia a sondagem de caminhos web; uma nova página Usuários de autenticação gerencia os usuários compartilhados e o OIDC; usuários compartilhados podem trocar a própria senha; sites podem fechar a conexão ao negar acesso; as rotas de túneis Cloudflare com token podem ser editadas no Gately; os logs ganham um filtro Excluir.

## [v0.6.1](/pt-BR/news/v0.6.1)

30 de outubro de 2026 · Correção de segurança: contas e tokens de API somente leitura não conseguem mais ler em texto puro as variáveis de ambiente e os comandos de inicialização dos contêineres; certificados podem ser emitidos somente por IPv4 ou somente por IPv6; a página do Docker não atualiza nem recria mais o próprio contêiner do Gately; notificações e logs seguem o idioma da interface de administração.

## [v0.6.0.4](/pt-BR/news/v0.6.0.4)

29 de outubro de 2026 · Adiciona um aplicativo LuCI para OpenWrt que permite ver o estado, iniciar e parar o serviço e definir a porta de administração pelo LuCI; os sites de redirecionamento aceitam variáveis como `{path}`, `{1}` e `{STUN_NomeRegra_PORT}`; os usuários compartilhados e os clientes OIDC das configurações globais aparecem como resumos e são editados em uma janela.

## [v0.6.0.3](/pt-BR/news/v0.6.0.3)

28 de outubro de 2026 · Corrige um Gately local que recebe HTTP em texto puro de uma origem PROXY confiável e não reconhecia que o visitante usava HTTPS, o que fazia falhar o login OIDC com emissor https, deixava cookies sem Secure e causava loops de redirecionamento.

## [v0.6.0.2](/pt-BR/news/v0.6.0.2)

28 de outubro de 2026 · Corrige o terminal web parado em "Conectando" ao abrir pela área de trabalho do fnOS, o File Browser que não iniciava com um diretório de configuração relativo e as respostas da API em idiomas diferentes do chinês simplificado que traduziam parte do texto em chinês digitado pelos usuários.

## [v0.6.0.1](/pt-BR/news/v0.6.0.1)

27 de outubro de 2026 · O DNS dinâmico e o redirecionamento de portas ganham grupos, ordenação e busca; as páginas Serviço web, DNS dinâmico e redirecionamento de portas permitem definir o grupo de vários itens de uma vez, arrastar vários itens marcados juntos e renomear grupos.

## [v0.6.0](/pt-BR/news/v0.6.0)

27 de outubro de 2026 · Várias instâncias de frpc e frps; o Serviço web envia usuários conectados para seus próprios backends, agrupa, ordena e pesquisa sites e pode encaminhar os cookies de login do Gately; certificados detectam a zona DNS de subdomínios delegados; senhas e chaves salvas podem ser exibidas sob demanda.

## [v0.5.9.1](/pt-BR/news/v0.5.9.1)

26 de outubro de 2026 · Listeners HTTPS do Serviço web podem aceitar HTTP na mesma porta (redirecionar ou servir); instâncias do File Browser aceitam URLs de acesso; salvar uma instância do File Browser ou um túnel do Cloudflare editados não falha mais.

## [v0.5.9](/pt-BR/news/v0.5.9)

26 de outubro de 2026 · File Browser gerenciado pelo Gately; certificados de endereço IP e de curta duração; instalação, atualização, reversão e desinstalação online de frp, cloudflared, Tailscale e File Browser; os usuários compartilhados dos serviços de arquivos ganham uma página própria.

## [v0.5.8.1](/pt-BR/news/v0.5.8.1)

26 de outubro de 2026 · WebDAV, FTP e SMB compartilham uma lista de usuários compartilhados; o Serviço Web ganha o tipo de site Fechar conexão e registra Referer e User-Agent; o frps pode escutar em endereços escolhidos; os botões de copiar funcionam via HTTP.

## [v0.5.8](/pt-BR/news/v0.5.8)

25 de outubro de 2026 · Provedor de identidade OIDC embutido para que usuários compartilhados entrem no Gitea, no Grafana e em outros aplicativos; novo Serviço SMB; todos os logs podem ser filtrados; os grupos de regras do WAF podem ser reordenados; os cabeçalhos dos sites podem ser escolhidos entre entradas comuns.

## [v0.5.7](/pt-BR/news/v0.5.7)

24 de outubro de 2026 · Montagens de armazenamento se conectam a compartilhamentos SMB; os temas viram 15 paletas com claro e escuro, destaque e cantos personalizáveis; a interface de administração é transferida compactada e o binário ficou cerca de 11% menor.

## [v0.5.6.4](/pt-BR/news/v0.5.6.4)

23 de outubro de 2026 · A implantação automática de certificados copia para vários diretórios locais, cada um com seu comando, e aceita nomes de arquivo personalizados para o certificado e a chave.

## [v0.5.6.3](/pt-BR/news/v0.5.6.3)

23 de outubro de 2026 · Corrige a visão geral que ocultava a interface br-lan no OpenWrt e o fuso horário que não podia ser definido, com o horário sempre em UTC.

## [v0.5.6.2](/pt-BR/news/v0.5.6.2)

23 de outubro de 2026 · Novo visual das páginas de login e de erro do serviço web, com a verificação em duas etapas em uma janela. Corrige o módulo Docker que não conectava no Docker 29, a visão geral que aparecia por um instante antes da página de login e credenciais Cloudflare e registros DDNS renomeados importados do Lucky que não sincronizavam.

## [v0.5.6.1](/pt-BR/news/v0.5.6.1)

22 de outubro de 2026 · Corrige as regras de firewall gravadas pela imagem Docker que faziam um nft antigo no host travar.

## [v0.5.6](/pt-BR/news/v0.5.6)

22 de outubro de 2026 · Nova prevenção de intrusão: regras de logs no estilo fail2ban, portas armadilha e detecção de varredura, com bloqueios sincronizados no nftables.

## [v0.5.5.2](/pt-BR/news/v0.5.5.2)

22 de outubro de 2026 · Corrige a leitura de arquivos sensíveis do diretório de configuração por outros usuários locais no fnOS e em sistemas de arquivos semelhantes.

## [v0.5.5.1](/pt-BR/news/v0.5.5.1)

21 de outubro de 2026 · Os logs de execução são gravados em disco e sobrevivem a reinícios e atualizações.

## [v0.5.5](/pt-BR/news/v0.5.5)

21 de outubro de 2026 · Importação de configurações do nginx, implantação automática de certificados em outros hosts e contêineres, WAF com suporte a uploads grandes e WebDAV, listas de IP assinadas e novas verificações de cobertura de certificados e conflitos do frp no autodiagnóstico.

## [v0.5.4](/pt-BR/news/v0.5.4)

21 de outubro de 2026 · Atualização online para instalações binárias no Linux, sem precisar recriar contêineres LXC do PVE; novos pacotes para OpenWrt (.ipk / .apk).

## [v0.5.3](/pt-BR/news/v0.5.3)

21 de outubro de 2026 · Aplicativo nativo para fnOS, integrado ao gateway unificado do fnOS e com login automático para administradores do fnOS pela sessão do fnOS; módulos de recursos podem ser ativados ou desativados.

## [v0.5.2](/pt-BR/news/v0.5.2)

20 de outubro de 2026 · O roteamento SNI permite que vários serviços compartilhem a porta 443, os Serviços Web podem substituir o nginx, os usuários compartilhados ganham TOTP e login único, e uma comparação de desempenho com haproxy + nginx.

## [v0.5.0](/pt-BR/news/v0.5.0)

19 de outubro de 2026 · Log de auditoria, histórico de configuração e reversão, passkey, contas somente leitura, ACME HTTP-01, HTTP/3, protocolo PROXY, métricas globais do Prometheus, autodiagnóstico de rede e versões assinadas.
