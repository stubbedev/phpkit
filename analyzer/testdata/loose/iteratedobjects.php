<?php
namespace Loose\Iteratedobjects;
function read(string $dir): void {
    foreach (new \RecursiveIteratorIterator(new \RecursiveDirectoryIterator($dir)) as $file) {
        if (!$file->isFile()) { continue; }
        echo strlen(file_get_contents($file) ?: '');
    }
}
