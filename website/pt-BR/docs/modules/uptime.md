# Monitoramento de disponibilidade

O monitoramento de disponibilidade verifica periodicamente endereços HTTP/HTTPS, portas TCP e a conectividade ICMP de hosts, registra cada resultado e a disponibilidade das últimas 24 horas e envia avisos pela [Central de notificações](/pt-BR/docs/modules/notify) quando um alvo cai ou se recupera. A página de administração fica na barra lateral, grupo "Monitoramento e diagnóstico" → "Monitoramento de disponibilidade". Compilações personalizadas podem omitir o módulo (tag `no_uptime`, veja [Compilação personalizada](/pt-BR/docs/modules/#custom-build)).

O módulo vem desativado. A amostragem começa quando o interruptor "Ativar" no topo da página é ligado.

## Tipos de monitor

| Tipo | O que é verificado |
| --- | --- |
| HTTP / HTTPS | Envia uma requisição GET ou HEAD; um código de status dentro do intervalo esperado (por exemplo `200-399`) conta como sucesso. É possível informar uma palavra-chave que deve estar no corpo da resposta (apenas com GET) e ignorar a verificação do certificado |
| TCP | Uma conexão bem-sucedida a `host:porta` conta como sucesso |
| ICMP | Envia um ping ao host. Enviar ICMP exige permissão do sistema; sem ela a verificação falha e o motivo é exibido |

## Parâmetros de verificação

| Campo | Descrição |
| --- | --- |
| Intervalo | De 10 segundos a 1 dia, padrão 60 segundos |
| Tempo limite | De 1 a 60 segundos, padrão 10, deve ser menor que o intervalo |
| Falhas consecutivas | Padrão 2. O alvo é declarado fora do ar apenas após essa quantidade de falhas seguidas; um único sucesso o recupera |

As verificações de um mesmo monitor nunca se sobrepõem. "Verificar agora" executa um monitor imediatamente. Ao editar, "Testar" executa uma vez o conteúdo atual do formulário (os endpoints de verificação imediata e de teste aceitam apenas sessões autenticadas; tokens de API não podem chamá-los). Pelo mesmo motivo, tokens de API não podem criar nem copiar monitores, nem alterar o tipo, o destino, o método da requisição, os códigos de status esperados, a palavra-chave ou a verificação do certificado. Outras configurações, como nome, intervalo e notificações, além de ativar, desativar e excluir, continuam disponíveis.

## Configurações globais

| Configuração | Padrão | Máximo |
| --- | --- | --- |
| Verificações simultâneas | 4 | 32 |
| Dias de retenção das amostras | 7 | 90 |
| Limite de armazenamento | 64 MB | 1024 MB |

São permitidos até 200 monitores e 100 janelas de manutenção. As amostras ficam em `uptime/` dentro do diretório de configuração. Após uma reinicialização, o último estado é restaurado, e alvos que continuam fora do ar não geram um segundo alerta.

## Alertas

Mudanças de estado publicam os eventos `uptime.down` e `uptime.up`, que a Central de notificações envia conforme suas regras: marque os dois eventos em uma regra de notificação. As notificações podem ser desativadas por monitor; nesse caso as mudanças de estado apenas são registradas.

Se a Central de notificações não estiver compilada ou estiver desativada, a página exibe um aviso e as mudanças de estado aparecem somente na [linha do tempo de falhas](/pt-BR/docs/guide/timeline).

## Janelas de manutenção

As janelas de manutenção cobrem paradas planejadas e podem se aplicar apenas a alguns monitores. Há três agendamentos:

- Única: um horário de início e um de término;
- Diária: um horário de início `HH:MM` (no fuso horário da instância) e uma duração em minutos;
- Semanal: a configuração diária mais os dias da semana.

Durante a janela, a amostragem e o registro continuam. As amostras são marcadas como em manutenção, não entram na disponibilidade de 24 horas e nenhum alerta é enviado. Quando a janela termina, se o estado do monitor for diferente do último estado notificado (por exemplo, ainda fora do ar), um aviso é enviado.

## Ligação com a linha do tempo de falhas

Os detalhes de um monitor levam aos seus registros na [linha do tempo de falhas](/pt-BR/docs/guide/timeline), e suas quedas e recuperações são incorporadas à linha do tempo do objeto correspondente.

## API

Os endpoints para ler e alterar monitores e janelas de manutenção estão na [referência da API](/pt-BR/docs/reference/api-reference).
