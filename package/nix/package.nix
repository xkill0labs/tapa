{
  lib,
  buildGoModule,
  fetchFromGitHub,
}:

buildGoModule rec {
  pname = "tapa";
  version = "0.4.0";

  src = fetchFromGitHub {
    owner = "xkill0labs";
    repo = "tapa";
    rev = "v${version}";
    sha256 = "sha256-yfZcmqxHVvYgtDp6glleFrcnMBQii1PvQIaga/6d5hs=";
  };

  vendorHash = "sha256-qykRlkD7J9Dx+l7SoQF1wUvs90wjj6oN0dY8kl/q3kI=";

  subPackages = [ "cmd/tapa" ];

  meta = with lib; {
    description = "it turns typing into pretty bars. that's it :)";
    homepage = "https://github.com/xkill0labs/tapa";
    license = licenses.mit;
    platforms = platforms.linux;
    mainProgram = "tapa";
  };
}
