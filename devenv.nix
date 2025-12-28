{ pkgs, lib, config, inputs, ... }:

{
  env.DOPPELGONER_CONFIG = "${config.env.DEVENV_ROOT}/.config/doppelgoner/config.toml";

  packages = [
    pkgs.golangci-lint
    pkgs.goreleaser
    pkgs.vhs
    pkgs.gopls
    pkgs.delve
    pkgs.gotools
  ];

  languages.go = {
    enable = true;
    package = pkgs.go_1_25;
  };

  languages.javascript = {
    enable = true;
  };

  scripts.build.exec = ''
    go build -o bin/doppelgoner ./cmd/doppelgoner
  '';

  scripts.test.exec = ''
    go test -race -cover ./...
  '';

  scripts.lint.exec = ''
    golangci-lint run
  '';

  scripts.benchmark.exec = ''
    go test -bench=. -benchmem ./...
  '';

  enterShell = ''
    echo "doppelgoner dev environment"
    go version
  '';

  enterTest = ''
    echo "Running tests"
    go test -race -cover ./...
  '';

  git-hooks.hooks = {
    golangci-lint.enable = true;
    gotest.enable = true;
  };
}
