# handyman

TUI leve para gerenciar serviços em qualquer distribuição Linux (e macOS).
Detecta o init system, lista os serviços, destaca os que falharam e mostra os
logs do serviço selecionado.

Site: https://floatingskies.github.io/handyman/

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- Serviços `failed` aparecem no topo, em vermelho.
- Detecta a distro em `/etc/os-release` e o init system automaticamente.
- Inits suportados: **systemd**, **OpenRC**, **runit**, **dinit**, **s6-rc**, **SysVinit** e **launchd**.
- Elevação: `pkexec`, `sudo`, `doas` ou `run0` (ou root direto). O terminal é liberado para a senha e volta em seguida.
- Nomes de serviço são validados antes de qualquer comando privilegiado.

## Instalação em uma linha

```sh
curl --proto '=https' --tlsv1.2 -fsSL https://raw.githubusercontent.com/floatingskies/handyman/main/install.sh | sh
```

O script baixa o código, compila e instala o binário em `~/.local/bin`.
Ele avisa se essa pasta não estiver no `PATH`.

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/handyman
make install               # instala em /usr/local/bin (pede sudo)
make install PREFIX=$HOME/.local   # instala em ~/.local/bin
make run
make test
make doctor                # mostra distro, init e ferramentas detectadas
```

Dependências de sistema: as ferramentas do seu init (`systemctl`/`journalctl`,
`rc-service`/`rc-status`/`rc-update`, `sv`, `dinitctl`, `s6-rc`, `service`,
`launchctl`). Opcionais: `pkexec`, `sudo`, `doas`, `run0`.

## Linha de comando

```sh
handyman --doctor          # distro, init, elevação e ferramentas
handyman --list            # lista serviços e sai
handyman --init openrc     # força um backend de init
handyman --version
```

## Atalhos

| Tecla | Ação |
| --- | --- |
| `s` / `x` / `r` | start / stop / restart do serviço |
| `e` | enable ou disable no boot |
| `j`/`k`, setas | navegar |
| `g`/`G` | topo / fim |
| `/` | filtrar por nome, estado ou descrição |
| `J`/`K` | rolar os logs |
| `R` | recarregar a lista |
| `Esc` | limpar filtro, fechar diálogo |
| `y`/`n` | confirmar / cancelar |
| `q`, `Ctrl+C` | sair |

No systemd, units de usuário aparecem com `@` antes do nome.

## Hyprland

```ini
windowrulev2 = float, class:^(handyman)$
windowrulev2 = size 1000 650, class:^(handyman)$
windowrulev2 = center, class:^(handyman)$
windowrulev2 = suppressevent maximize, class:^(handyman)$

bind = SUPER SHIFT, S, exec, foot -a handyman -e handyman
```

Para Alacritty, use `alacritty --class handyman -e handyman`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/handyman": {
    "format": "󰒓",
    "tooltip": true,
    "tooltip-format": "handyman",
    "on-click": "foot -a handyman -e handyman"
}
```

Inclua `"custom/handyman"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-handyman {
    padding: 0 10px;
    color: @foreground;
}

#custom-handyman:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
