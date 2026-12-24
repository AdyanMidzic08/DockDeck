# DockDeck Design

The design for the DockDeck frontend. It was made in Figma and is meant to be rebuilt in Vue.

- [Figma file](https://www.figma.com/design/RN8zEeqkW6iFN6Ks3P4fZP)
- [Clickable prototype, starting at the login](https://www.figma.com/proto/RN8zEeqkW6iFN6Ks3P4fZP/DockDeck?node-id=4-2&starting-point-node-id=4-2)

The Figma file has two pages:

- `Prototyp`: all screens, light in the upper row and dark in the lower row
- `Bausteine`: the components and a table with all colors and font sizes

The images in `screens/` are exports. Figma is the source, so export them again after a change.

## Idea

Every row in the list is a shipping container. The ribbed block on the left shows the status color.
Everything else stays quiet, so a problem is visible at first glance. Green, amber, red and grey are
used for container states only, except for red on the button that confirms stopping.

## Screens

All screens are 1440 × 900 px with a content width of 1200 px.

### Login

![Login](screens/login.png)

### Container list

![Container list](screens/container-list.png)

### Container detail

![Container detail](screens/container-detail.png)

### Dark mode

![Container list in dark mode](screens/container-list-dark.png)

The list and the detail page also exist as "startet neu" and "gestoppt". The dialog that confirms
stopping is a separate frame.

## Flow

| Where | Action | Result |
| :--- | :--- | :--- |
| Login | Anmelden | Container list |
| List | Container name | Detail page |
| List, detail | Stoppen | Dialog, then "gestoppt" after confirming |
| List, detail | Neustart | "startet neu", then running again (1.5 seconds in the prototype) |
| List, detail | Starten | Running |
| Detail | Zurück zu allen Containern | Container list |
| Header | Dunkles Design / Helles Design | Switches the theme |
| Header | Abmelden | Login |

Only the container `web` is clickable in the prototype. The other rows are sample data.

## Components

The names can be used for the Vue components.

| Component | Variants | Purpose |
| :--- | :--- | :--- |
| `AppButton` | primary, secondary, danger, each as default, hover, disabled | All buttons |
| `AppHeader` | none | Logo, theme switch, logout |
| `AppLogo` | none | Logo in the header and on the login |
| `ThemeToggle` | light, dark | Switches the theme |
| `TextField` | default, focus | Input with label |
| `StatusBadge` | running, restarting, exited | Container status |
| `HealthBadge` | healthy, unhealthy, none | Result of the Docker health check |
| `ContainerRow` | running, unhealthy, restarting, exited | One row in the list |
| `MetricCard` | cpu, memory, stopped | Chart for CPU or RAM |
| `ConfirmDialog` | none | Confirmation before stopping |

## Colors

These variables replace the Vite default colors in `Frontend/src/style.css`.

| Variable | Light | Dark | Used for |
| :--- | :--- | :--- | :--- |
| `--bg` | `#E9EEF2` | `#0E1B28` | Page background |
| `--surface` | `#FFFFFF` | `#172A3B` | Rows, cards, header, dialog |
| `--text` | `#4A5C6D` | `#A3B5C5` | Secondary text |
| `--text-h` | `#10263B` | `#EDF3F8` | Headings and main text |
| `--border` | `#C9D4DD` | `#2C4358` | Dividers, chart grid |
| `--border-strong` | `#6F8394` | `#6C879E` | Inputs, secondary buttons |
| `--accent` | `#0A5A9C` | `#6DB5F2` | Primary button, links, chart line |
| `--accent-hover` | `#084A81` | `#93C9F7` | Primary button on hover |
| `--accent-bg` | `#0A5A9C`, 12 % | `#6DB5F2`, 16 % | Chart area, secondary button on hover |
| `--on-accent` | `#FFFFFF` | `#0E1B28` | Text on primary and danger buttons |
| `--status-running` | `#1E7A46` | `#5CC98A` | Running, healthy |
| `--status-restarting` | `#8F5600` | `#E5AC4D` | Restarting |
| `--status-unhealthy` | `#B42318` | `#FF8A7A` | Unhealthy, danger button |
| `--status-unhealthy-hover` | `#8F1B12` | `#FFA99D` | Danger button on hover |
| `--status-exited` | `#5E6E7D` | `#94A6B6` | Stopped |
| `--rib` | `#10263B`, 22 % | `#0E1B28`, 32 % | Ribs on the status block |
| `--scrim` | `#10263B`, 55 % | `#000000`, 65 % | Background behind the dialog |

## Typography

Barlow is used for the interface. IBM Plex Mono is used for logs, image names, ports and IDs.
Both fonts have to be added to the frontend.

| Style | Font | Size / line height |
| :--- | :--- | :--- |
| title | Barlow SemiBold | 32 / 40 px |
| heading | Barlow SemiBold | 20 / 28 px |
| label | Barlow SemiBold | 16 / 24 px |
| body | Barlow Regular | 16 / 24 px |
| small | Barlow Regular | 14 / 20 px |
| small-strong | Barlow SemiBold | 14 / 20 px |
| mono | IBM Plex Mono Regular | 13 / 20 px |

## Notes for the rebuild

The ribbed status block needs only one gradient on top of the status color:

```css
.status-block {
  background-color: var(--status-running);
  background-image: repeating-linear-gradient(90deg, transparent 0 4px, var(--rib) 4px 8px);
}
```

Two things should differ from the prototype:

- **Health:** "Keine Prüfung" should only appear when a container has no health check. The prototype
  also shows it for `web` while it is stopped or restarting. Docker also reports `starting`, which has
  no badge yet.
- **Links:** Container names in the list open the detail page and should be underlined. Figma did not
  apply the underline there.

## Not designed yet

- Mobile layout
- Empty and error states, including a failed login
- Audit log and user management
