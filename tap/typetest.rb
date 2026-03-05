# This formula is managed by GoReleaser and is updated automatically on each
# tagged release. Manual edits will be overwritten.
#
# To install typetest via Homebrew:
#   brew tap lleadbet/typetest https://github.com/lleadbet/typetest
#   brew install typetest
class Typetest < Formula
  desc "A fully offline typing test for your terminal"
  homepage "https://github.com/lleadbet/typetest"
  version "0.1.0"
  license "MIT"

  on_macos do
    if Hardware::CPU.arm?
      url "https://github.com/lleadbet/typetest/releases/download/v0.1.0/typetest_Darwin_arm64.tar.gz"
      sha256 "PLACEHOLDER_SHA256_MACOS_ARM64"
    else
      url "https://github.com/lleadbet/typetest/releases/download/v0.1.0/typetest_Darwin_amd64.tar.gz"
      sha256 "PLACEHOLDER_SHA256_MACOS_AMD64"
    end
  end

  on_linux do
    if Hardware::CPU.arm?
      url "https://github.com/lleadbet/typetest/releases/download/v0.1.0/typetest_Linux_arm64.tar.gz"
      sha256 "PLACEHOLDER_SHA256_LINUX_ARM64"
    else
      url "https://github.com/lleadbet/typetest/releases/download/v0.1.0/typetest_Linux_amd64.tar.gz"
      sha256 "PLACEHOLDER_SHA256_LINUX_AMD64"
    end
  end

  def install
    bin.install "typetest"
  end

  test do
    system "#{bin}/typetest", "--help"
  end
end
