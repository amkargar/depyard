# Frontend design system

Use the official shadcn-vue **Reka Maia** style, **Neutral** theme, **Figtree** font,
and Lucide icons. `components.json` is the source of truth.

- Generate or update `assets/css/tailwind.css` and everything under
  `components/ui/` exclusively with the official `shadcn-vue@latest` CLI.
- Never hand-edit, patch, restyle, or regenerate those files with another tool,
  including formatters. Do not add custom component variants there.
- Install required UI components with `npx shadcn-vue@latest add <component>`.
  Use the CLI's overwrite option for intentional component regeneration.
- Build application screens outside `components/ui/` using the installed
  components, their documented variants, semantic theme tokens, and Tailwind
  utilities for layout. Do not add custom CSS, inline styles, hardcoded palette
  colors, gradients, or visual overrides on generated controls.
- Use `UiCardContent`, standard `UiTable` parts, `UiTabs` parts, `UiLabel`,
  `UiInput`, `UiCheckbox`, and `UiButton` rather than styled native equivalents.
- Use the `cn` package when merging classes. Import application icons from
  `@lucide/vue`.
- Keep Figtree self-hosted through `@fontsource-variable/figtree` in Nuxt's CSS
  entries. The CLI-generated theme uses the `Figtree Variable` family name.
- Run `npm run typecheck` and `npm run generate` after changes. Preserve registry
  behavior, authentication, permissions, and mobile navigation.

The initial migration used these official CLI operations:

```sh
npx shadcn-vue@latest init --base reka --style maia --font figtree --base-color neutral --icon-library lucide --no-rtl --no-pointer --force --reinstall --yes
npx shadcn-vue@latest add 'https://shadcn-vue.com/init?base=reka&style=maia&baseColor=neutral&theme=neutral&iconLibrary=lucide&font=figtree&rtl=false&menuAccent=subtle&menuColor=default&radius=default&template=nuxt' --overwrite --yes
```
