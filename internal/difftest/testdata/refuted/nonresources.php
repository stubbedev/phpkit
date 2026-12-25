<?php

use GuzzleHttp\Psr7\Stream;
use Illuminate\Filesystem\FilesystemAdapter;
use Illuminate\Filesystem\ReadThroughFilesystemAdapter;
use League\Flysystem\Config;
use League\Flysystem\Filesystem;
use Symfony\Component\Console\Output\StreamOutput;

$rejected = 0;
foreach ([Stream::class, StreamOutput::class] as $class) {
    try {
        new $class('text');
    } catch (InvalidArgumentException) {
        ++$rejected;
    }
}

$resource = fopen('php://memory', 'r');
$stream = new Stream($resource);
fclose($resource);
$stream->close();

$disk = new class() extends FilesystemAdapter {
    public function __construct()
    {
    }

    public function readStream($path)
    {
        return fopen('php://memory', 'r');
    }

    public function writeStream($path, $resource, array $options = [])
    {
        return fclose($resource);
    }
};
$drive = new class() extends Filesystem {
    public int $closed = 0;

    public function __construct()
    {
    }

    public function readStream(string $location)
    {
        return fopen('php://memory', 'r');
    }

    public function writeStream(string $location, $contents, array $config = []): void
    {
        $this->closed += (int) fclose($contents);
    }

    public function fileExists(string $location): bool
    {
        return $location === 'source' && $this->closed === 0;
    }
};
$fallback = clone $drive;
$through = new ReadThroughFilesystemAdapter(new class($drive) extends Filesystem {
    public function __construct(private Filesystem $drive)
    {
    }

    public function writeStream(string $location, $contents, array $config = []): void
    {
        $this->drive->writeStream($location, $contents, $config);
    }

    public function fileExists(string $location): bool
    {
        return false;
    }
}, $fallback);
$through->copy('source', 'target', new Config());

return $rejected === 2 && !$stream->isReadable() && $drive->closed === 1 && $disk->copyToDisk(clone $disk, 'source', 'target');
