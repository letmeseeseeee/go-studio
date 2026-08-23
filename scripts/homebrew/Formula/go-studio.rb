class GoStudio < Formula
  desc "Self-hosted AI agent workspace built with Go"
  homepage "https://github.com/letmeseeseeee/go-studio"
  version "0.1.0"
  license "MIT"

  if OS.mac?
    if Hardware::CPU.intel?
      url "https://github.com/letmeseeseeee/go-studio/releases/download/v#{version}/go-studio-darwin-amd64"
      sha256 :no_check
    elsif Hardware::CPU.arm?
      url "https://github.com/letmeseeseeee/go-studio/releases/download/v#{version}/go-studio-darwin-arm64"
      sha256 :no_check
    end
  elsif OS.linux?
    if Hardware::CPU.intel?
      url "https://github.com/letmeseeseeee/go-studio/releases/download/v#{version}/go-studio-linux-amd64"
      sha256 :no_check
    elsif Hardware::CPU.arm?
      url "https://github.com/letmeseeseeee/go-studio/releases/download/v#{version}/go-studio-linux-arm64"
      sha256 :no_check
    end
  end

  def install
    binary = Dir["go-studio-*"].first
    bin.install binary => "gostudio"
  end

  test do
    system "#{bin}/gostudio", "--version"
  end
end
