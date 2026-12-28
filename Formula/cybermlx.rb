class Cybermlx < Formula
  desc "Reproducible cybersecurity MLX models for Apple Silicon"
  homepage "https://github.com/ruimya/cybermlx"
  url "https://github.com/ruimya/cybermlx/releases/download/v0.1.0/cybermlx-darwin-arm64.tar.gz"
  version "0.1.0"
  sha256 "574ab0c04e806d1fc6de597c86c4c9ceb28d459848964c62c54122850ffd8dcb"
  license all_of: ["Apache-2.0", "MIT"]

  depends_on arch: :arm64
  depends_on macos: :sonoma

  def install
    bin.install "cybermlx", "inferrax"
    (share/"licenses/cybermlx").install "LICENSE", "NOTICE", "THIRD_PARTY.md"
    (share/"licenses/inferrax").install "INFERAX_LICENSE" => "LICENSE"
  end

  def caveats
    <<~EOS
      CyberMLX includes everything needed to run supported models. Models remain
      separate under ~/Models; Homebrew never deletes those files.

      Get started with one guided command:
        cybermlx setup

      It shows the model, paths, and download size before asking for confirmation.
    EOS
  end

  test do
    assert_match "cybermlx #{version}", shell_output("#{bin}/cybermlx version")
    assert_match "inferrax 0.1.1", shell_output("#{bin}/inferrax --version")
  end
end
