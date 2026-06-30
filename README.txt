gotmpl

A small CLI tool for rendering text/template (https://pkg.go.dev/text/template).

Example

  # pass json string to -data
  echo '{{ .foo }}' | gotmpl -data '{"foo": "bar"}'

  # pass json file path to -data
  echo '{{ .foo }}' | gotmpl -data <(echo '{"foo": "bar"}')

Functions

  # list available template functions with their signatures
  gotmpl -funcs

License

  MIT
