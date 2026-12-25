<?php

use Symfony\Component\String\Inflector\EnglishInflector;

foreach (['PLURAL_MAP', 'SINGULAR_MAP'] as $map) {
    foreach ((new ReflectionClassConstant(EnglishInflector::class, $map))->getValue() as [$suffix, $length]) {
        if (strlen($suffix) !== $length) {
            return false;
        }
    }
}

$units = ['B', 'KB', 'MB', 'GB', 'TB', 'PB', 'EB', 'ZB', 'YB'];
for ($i = 0, $bytes = PHP_FLOAT_MAX; abs($bytes) / 1024 > 0.9 && $i < count($units) - 1; $i++) {
    $bytes /= 1024;
}

return $units[$i] === 'YB';
