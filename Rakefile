task :default => [:fmt, :build]

task :fmt do
  sh "go fmt"
end

task :build do
  sh "go build -o bin/h"
end

namespace :build do
  desc "build for linux"
  task :linux do
    sh "GOOS=linux GOARCH=amd64 go build -o bin/h-linux-amd64"
    sh "GOOS=linux GOARCH=arm64 go build -o bin/h-linux-arm64"
  end

  desc "build for windows"
  task :windows do
    sh "GOOS=windows GOARCH=amd64 go build -o bin/h.exe"
  end
end

namespace :braile do
  desc "group chars by number of dots"
  task :by_dots do
    require 'unicode/name'

    h = {}
    256.times.map{ |i| [0x2800 + i].pack('U') }.each do |c|
      name = Unicode::Name.of(c)
      ndots = 0
      if name =~ /BRAILLE PATTERN DOTS-(\d+)$/
        ndots = $1.to_s.size
      end

      h[ndots] ||= ""
      h[ndots] << c
    end

    h.keys.sort.each do |ndots|
      puts "#{ndots}: #{h[ndots].inspect}"
    end
  end

  desc "group chars by number code"
  task :by_code do
    0x2800.upto(0x28FF).to_a.each_slice(0x20) do |slice|
      s = ""
      slice.each do |code|
        s << [code].pack('U')
      end
      printf "%s // %02x-%02x\n", s.inspect, slice.first, slice.last
    end
  end
end
