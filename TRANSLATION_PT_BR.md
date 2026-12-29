# Tradução PT-BR do Wakapi (Mapa de Arquivos para Suporte i18n Upstream)

Este fork mantém o nome, a identidade visual e toda a funcionalidade original do **Wakapi** (`muety/wakapi`), adicionando tradução para **Português do Brasil (pt-BR)** diretamente nos templates e strings de interface.

## Arquivos traduzidos

| Arquivo | Escopo traduzido |
|---|---|
| `views/menu-main.tpl.html` | Barra de navegação principal, menu Recursos e menu do usuário |
| `views/time-picker.tpl.html` | Seletor de intervalos de tempo (Hoje, Ontem, Esta Semana, etc.) e formulário de datas |
| `views/entity-filter.tpl.html` | Rótulos e placeholders dos filtros (Projeto, Linguagem, Máquina, Etiqueta, Categoria) |
| `views/summary.tpl.html` | Cards de métricas, títulos de gráficos, estados vazios e tela de boas-vindas |
| `views/projects.tpl.html` | Página de Projetos, busca e paginação |
| `views/leaderboard.tpl.html` | Página de Classificação (Leaderboard) e filtros por linguagem |
| `views/settings.tpl.html` | Título, abas de Configurações, títulos de seções e botões Salvar |
| `views/login.tpl.html` | Tela de login |
| `views/signup.tpl.html` | Tela de cadastro |
| `views/footer.tpl.html` | Rodapé (mantendo créditos originais ao autor e link do repositório oficial) |
| `static/assets/js/summary.js` | Eixos e legendas dos gráficos (`Duração (hh:mm:ss)`, `Projetos`, `Horário`, `Categorias`) |
| `static/assets/js/components/entity-filter.js` | Mapeamento de nomes dos filtros no dropdown |

> Este mapeamento facilita a extração futura dessas strings para um sistema oficial de i18n (`locales/pt-BR.json` / `en.json`) no repositório `muety/wakapi`.
