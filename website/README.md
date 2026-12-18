# Handyman website

Static site for [Handyman](https://github.com/floatingskies/handyman), built with
[Go on Cherrygum](https://github.com/floatingskies/go-on-cherrygum).

## Build

Requires Go 1.22+ and the `cherrygum` CLI.

```sh
cherrygum build --base-url /handyman
```

The site is generated into `dist/`. The workflow in `.github/workflows/pages.yml`
builds it and publishes it to GitHub Pages on every push to `main` that changes
`website/`.
