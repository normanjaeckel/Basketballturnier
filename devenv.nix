{
  pkgs,
  ...
}:

{
  # See full reference at https://devenv.sh/reference/options/
  packages = [
    pkgs.git
    pkgs.templ
  ];
  languages.go.enable = true;
}
