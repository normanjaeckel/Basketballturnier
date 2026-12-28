{
  pkgs,
  ...
}:

{
  # See full reference at https://devenv.sh/reference/options/

  packages = [ pkgs.git ];

  languages.go.enable = true;
}
