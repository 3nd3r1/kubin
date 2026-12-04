{
  description = "Capture a broken Kubernetes cluster with one command and share it as a link";

  inputs = {
    nixpkgs.url = "github:NixOS/nixpkgs/nixpkgs-unstable";
  };

  outputs =
    { self, nixpkgs }:
    let
      systems = [
        "x86_64-linux"
        "aarch64-linux"
        "x86_64-darwin"
        "aarch64-darwin"
      ];
      forAllSystems = f: nixpkgs.lib.genAttrs systems (system: f nixpkgs.legacyPackages.${system});
    in
    {
      packages = forAllSystems (
        pkgs:
        let
          version = "0.1.0";
          commit = self.shortRev or self.dirtyShortRev or "dev";
          kubin = pkgs.buildGoModule {
            pname = "kubin";
            inherit version;

            src = ./cli;

            vendorHash = "sha256-ktWhId8XjhkrBc3YFldZBTSeUzjhbPjgGG2NARsyzRc=";

            nativeBuildInputs = [ pkgs.installShellFiles ];

            ldflags = [
              "-s"
              "-w"
              "-X github.com/3nd3r1/kubin/cli/cmd.version=v${version}"
              "-X github.com/3nd3r1/kubin/cli/cmd.commit=${commit}"
            ];

            postInstall = ''
              mv $out/bin/cli $out/bin/kubin
            ''
            + pkgs.lib.optionalString (pkgs.stdenv.buildPlatform.canExecute pkgs.stdenv.hostPlatform) ''
              installShellCompletion --cmd kubin \
                --bash <($out/bin/kubin completion bash) \
                --fish <($out/bin/kubin completion fish) \
                --zsh <($out/bin/kubin completion zsh)
            '';

            meta = {
              description = "Capture a broken Kubernetes cluster with one command and share it as a link";
              homepage = "https://github.com/3nd3r1/kubin";
              license = pkgs.lib.licenses.mit;
              mainProgram = "kubin";
              platforms = pkgs.lib.platforms.linux ++ pkgs.lib.platforms.darwin;
            };
          };
        in
        {
          inherit kubin;
          default = kubin;
        }
      );

      devShells = forAllSystems (pkgs: {
        default = import ./shell.nix { inherit pkgs; };
      });
    };
}
