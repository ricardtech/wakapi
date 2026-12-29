# Tradução Completa para Português do Brasil (`pt-BR`) — Wakapi

Este fork mantém o nome original **Wakapi** e os créditos ao autor original (**Ferdinand Mütsch / `muety/wakapi`**), traduzindo 100% da interface web, mensagens de retorno, e-mails e scripts de gráficos para Português do Brasil (`pt-BR`), servindo também como mapa de arquivos para uma futura implementação de i18n/multi-idiomas no repositório upstream.

## Arquivos traduzidos

### Templates Web (`views/`)
- `views/head.tpl.html` — título da página e metatags (`description`, `og:title`, `og:description`)
- `views/alerts.tpl.html` — prefixos `Erro:` e `Aviso:`
- `views/index.tpl.html` — página inicial (hero, estatísticas do servidor, recursos, botões de acesso)
- `views/login.tpl.html` — tela de login, WebAuthn/Passkey e opções de entrada
- `views/login-btn.tpl.html` — botões do cabeçalho (`Classificação`, `Entrar`)
- `views/signup.tpl.html` — criação de conta, validação, fuso horário e avisos
- `views/reset-password.tpl.html` — solicitação de redefinição de senha
- `views/set-password.tpl.html` — definição de nova senha
- `views/setup.tpl.html` — instruções de instalação e configuração do `wakatime-cli`
- `views/menu-main.tpl.html` — barra de navegação, dropdown de recursos, dropdown do usuário e popup de chave de API
- `views/footer.tpl.html` — rodapé (preservando os links oficiais e créditos ao Ferdi)
- `views/imprint.tpl.html` — título e idioma da página de aviso legal/privacidade
- `views/time-picker.tpl.html` — seletor de períodos, atalhos e intervalo personalizado
- `views/entity-filter.tpl.html` — componente de filtro por entidade
- `views/summary.tpl.html` — painel principal (KPIs, gráficos, filtros, alertas, estado vazio e boas-vindas)
- `views/projects.tpl.html` — listagem, busca e paginação de projetos
- `views/leaderboard.tpl.html` — classificação pública, abas e mensagens
- `views/settings.tpl.html` — todas as abas (`Conta`, `Dados`, `Permissões`, `Integrações`, `Assinatura`, `Chaves de API`, `Zona de Perigo`)

### Templates de E-mail (`views/mail/`)
- `views/mail/import_finished.tpl.html` — conclusão de importação do WakaTime
- `views/mail/report.tpl.html` — relatório semanal de estatísticas
- `views/mail/reset_password.tpl.html` — e-mail de redefinição de senha
- `views/mail/subscription_expiring.tpl.html` — aviso de expiração de assinatura
- `views/mail/wakatime_connection_failure.tpl.html` — falha de conexão com WakaTime
- `views/mail/tfooter.tpl.html` — rodapé dos e-mails

### Scripts Frontend (`static/assets/js/`)
- `static/assets/js/summary.js` — rótulos dos eixos e tooltips dos gráficos (`Tempo Total`, `Duração (hh:mm:ss)`, `Data`, `Horário`, `Projetos`, `Categorias`)
- `static/assets/js/login.js` — mensagens de erro WebAuthn
- `static/assets/js/components/entity-filter.js` — exibição traduzida dos tipos de filtro
- `static/assets/js/components/settings.js` — diálogos de confirmação e alertas
- `static/assets/js/components/time-picker.js` — fallback de seleção de período

### Backend / Rotas (`routes/`)
- `routes/routes.go` — função `typeName` usada nos seletores e regras de apelidos
- `routes/login.go`, `routes/misc.go`, `routes/subscription.go`, `routes/settings.go` — mensagens de sucesso e erro exibidas na interface
