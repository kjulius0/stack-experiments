{
  description = "Production-ready application stack demo";

  inputs = {
    # This version provides the engines for prisma 6.7.0
    nixpkgs.url = "github:NixOS/nixpkgs/dab3a6e781554f965bde3def0aa2fda4eb8f1708";
    flake-utils.url = "github:numtide/flake-utils";
  };

  outputs = { nixpkgs, flake-utils, ... }:
    flake-utils.lib.eachDefaultSystem (system:
      let
        pkgs = nixpkgs.legacyPackages.${system};
      in
      {
        devShells.default = pkgs.mkShell {
          buildInputs = with pkgs; [
            # Go development
            go
            golangci-lint
            gopls

            # Python development
            python311
            uv

            # Node.js for React frontend
            nodejs_20
            nodePackages.npm
            nodePackages.ts-node

            # Database tools
            postgresql
            prisma-engines

            # Protocol Buffers
            protobuf_29
            protoc-gen-go
            protoc-gen-go-grpc

            # Container and task management
            docker
            docker-compose
            docker-buildx
            go-task

            # OpenAPI tools
            openapi-generator-cli

            # Additional utilities
            jq
            curl
            git
          ];

          env = {
            # Prisma engine binaries
            PRISMA_QUERY_ENGINE_BINARY = "${pkgs.prisma-engines}/bin/query-engine";
            PRISMA_QUERY_ENGINE_LIBRARY = "${pkgs.prisma-engines}/lib/libquery_engine.node";
            PRISMA_FMT_BINARY = "${pkgs.prisma-engines}/bin/prisma-fmt";
            
            # Development environment
            DATABASE_URL = "postgresql://postgres:password@localhost:5432/myapp";
            PATH = "$PWD/node_modules/.bin/:$PATH";
          };

          hardeningDisable = [ "fortify" ];

          shellHook = ''
            echo "🚀 Production-ready application stack development environment"
            echo "- Go: $(go version)"
            echo "- Python: $(python --version 2>&1)"
            echo "- Node: $(node --version)"
            echo "- PostgreSQL: $(psql --version | head -1)"
            echo "- Docker: $(docker --version)"
            echo ""
            echo "Run 'task --list' to see available commands"
          '';
        };
      }
    );
}
