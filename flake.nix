{
  description = "A kubernetes operator for Cloudflare";

  inputs = {
    nixpkgs.url = "github:nixos/nixpkgs?ref=nixos-unstable";
    systems.url = "github:UnstoppableMango/nix-systems";

    # nixpkgs is deliberately not followed: kubepkgs' CI pushes these builds to
    # the shared unstoppablemango cachix cache, and following would change every
    # derivation hash and force a from-source build of the control plane.
    kubepkgs.url = "github:unmango/kubepkgs";

    flake-parts = {
      url = "github:hercules-ci/flake-parts";
      inputs.nixpkgs-lib.follows = "nixpkgs";
    };

    treefmt-nix = {
      url = "github:numtide/treefmt-nix";
      inputs.nixpkgs.follows = "nixpkgs";
    };

    gomod2nix = {
      url = "github:nix-community/gomod2nix";
      inputs.nixpkgs.follows = "nixpkgs";
      inputs.flake-utils.inputs.systems.follows = "systems";
    };

    mangonix = {
      url = "github:UnstoppableMango/nix";
      inputs.nixpkgs.follows = "nixpkgs";
      inputs.flake-parts.follows = "flake-parts";
      inputs.treefmt-nix.follows = "treefmt-nix";
      inputs.gomod2nix.follows = "gomod2nix";
      inputs.systems.follows = "systems";
    };
  };

  outputs =
    inputs@{ flake-parts, ... }:
    flake-parts.lib.mkFlake { inherit inputs; } {
      systems = import inputs.systems;

      imports = with inputs; [
        mangonix.flakeModules.ci
        systems.flakeModule
        treefmt-nix.flakeModule
      ];

      perSystem =
        {
          pkgs,
          system,
          inputs',
          ...
        }:
        let
          version = "0.10.0"; # x-release-please-version

          # The Kubernetes minor the envtest control plane runs. Bumping it is a
          # deliberate edit; kubepkgs supports 1.34 through 1.37.
          k8sMinor = "1.34";
          k8s = inputs'.kubepkgs.legacyPackages.kubernetes.${k8sMinor};

          envtest-assets = pkgs.callPackage ./nix/envtest.nix {
            inherit (k8s) kube-apiserver kubectl;
            inherit (k8s.deps) etcd;
          };
          operator = pkgs.callPackage ./nix { inherit envtest-assets version; };
        in
        {
          _module.args.pkgs = import inputs.nixpkgs {
            inherit system;
            overlays = with inputs; [
              gomod2nix.overlays.default
            ];
          };

          packages = {
            default = operator;
            image = pkgs.callPackage ./nix/image.nix { inherit operator; };
            inherit envtest-assets;
          };

          # `nix flake check` evaluates `packages` without building them, so the
          # operator is exposed as a check to make CI compile it and run the
          # suites in its checkPhase.
          checks.operator = operator;

          devShells.default = pkgs.mkShellNoCC {
            packages = with pkgs; [
              cloud-provider-kind
              cloudflared
              ginkgo
              gnumake
              go
              golangci-lint
              gomod2nix
              gopls
              kind
              kubebuilder
              kubectl
              kubernetes-controller-tools
              kubernetes-helm
              kustomize
              mockgen
              nixfmt
              skopeo
            ];

            KUBEBUILDER_ASSETS = "${envtest-assets}";
          };

          treefmt.programs = {
            gofmt.enable = true;
            nixfmt.enable = true;
            shfmt.enable = true;
          };
        };
    };
}
