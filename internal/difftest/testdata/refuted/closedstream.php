<?php

$closing = new class extends \Illuminate\Filesystem\FilesystemAdapter {
    public function __construct()
    {
    }

    public function writeStream($path, $resource, array $options = [])
    {
        return fclose($resource);
    }
};
$root = sys_get_temp_dir();
$local = new \League\Flysystem\Local\LocalFilesystemAdapter($root);
$source = new \Illuminate\Filesystem\FilesystemAdapter(new \League\Flysystem\Filesystem($local), $local);
$file = tempnam($root, 'phpkit');
$copied = $source->copyToDisk($closing, basename($file), 'copy');
unlink($file);

return $copied === true;
