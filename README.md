# arch-ops-services

TUI leve para serviços systemd no Arch Linux + Hyprland. Lista as units de
sistema e de usuário, destaca as que falharam e mostra o journal da unit
selecionada.

- Bubble Tea (Elm), Lip Gloss e Bubbles.
- Apenas cores ANSI 16: herda o tema do terminal (Tokyo Night, Catppuccin, Gruvbox, Nord, Pywal…).
- Serviços `failed` aparecem no topo, em vermelho.
- Ações de sistema passam por `pkexec` ou `sudo`. O terminal é liberado para a senha e volta em seguida.

## Compilar e instalar

Precisa de Go 1.24.2 ou mais novo.

```sh
make build                 # gera bin/arch-ops-services
make install               # instala em /usr/local/bin (pede sudo)
make install PREFIX=$HOME/.local   # instala em ~/.local/bin
make run
```

Dependências de sistema: `systemctl` e `journalctl`.

## Atalhos

| Tecla | Ação |
| --- | --- |
| `s` / `x` / `r` | start / stop / restart da unit |
| `e` | enable ou disable no boot |
| `j`/`k`, setas | navegar |
| `g`/`G` | topo / fim |
| `/` | filtrar por nome, estado ou descrição |
| `J`/`K` | rolar o journal |
| `R` | recarregar a lista |
| `Esc` | limpar filtro, fechar diálogo |
| `y`/`n` | confirmar / cancelar |
| `q`, `Ctrl+C` | sair |

Units de usuário aparecem com `@` antes do nome.

## Hyprland

```ini
windowrulev2 = float, class:^(arch-ops-services)$
windowrulev2 = size 1000 650, class:^(arch-ops-services)$
windowrulev2 = center, class:^(arch-ops-services)$
windowrulev2 = suppressevent maximize, class:^(arch-ops-services)$

bind = SUPER SHIFT, S, exec, foot -a arch-ops-services -e arch-ops-services
```

Para Alacritty, use `alacritty --class arch-ops-services -e arch-ops-services`.
O valor de `class:` precisa ser igual ao app-id do terminal.

Se a sua versão do Hyprland avisar que `windowrulev2` é antigo, use a sintaxe
equivalente dela; os nomes das regras são os mesmos.

## Waybar

Em `~/.config/waybar/config`:

```json
"custom/arch-ops-services": {
    "format": "󰒓",
    "tooltip": true,
    "tooltip-format": "arch-ops services",
    "on-click": "foot -a arch-ops-services -e arch-ops-services"
}
```

Inclua `"custom/arch-ops-services"` em `modules-right` (ou `modules-left`).
No `style.css`:

```css
#custom-arch-ops-services {
    padding: 0 10px;
    color: @foreground;
}

#custom-arch-ops-services:hover {
    background: @background-alt;
}
```

Troque `@foreground` e `@background-alt` pelas cores do seu tema.
