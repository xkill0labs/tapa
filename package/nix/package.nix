{
  lib,
  buildGoModule,
}:

buildGoModule rec {
  pname = "tapa";
  version = "0.5.0";

  # build from the checkout this flake lives in, so the package tracks the
  # tree (and its go.mod) instead of a tagged tarball that may not exist yet
  src = ../..;

  vendorHash = "sha256-A97DxyMwDkRdJupdR0UMs2qvraKBRegbxq8SuoEUoRw=";

  subPackages = [ "cmd/tapa" ];

  meta = with lib; {
    description = "it turns typing into pretty bars. that's it :)";
    homepage = "https://github.com/xkill0labs/tapa";
    changelog = "https://github.com/xkill0labs/tapa/blob/main/CHANGELOG.md";
    license = licenses.mit;
    platforms = platforms.linux;
    mainProgram = "tapa";
  };
}
