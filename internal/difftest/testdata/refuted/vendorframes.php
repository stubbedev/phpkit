<?php

declare(strict_types=1);

error_clear_last();

$read = static function (iterable $frames): array {
    $isVendorFrame = [];
    foreach ($frames as $i => $frame) {
        $isVendorFrame[$i] = str_contains($frame, 'vendor');
    }
    $read = [];
    foreach ($frames as $i => $frame) {
        $read[] = $isVendorFrame[$i];
    }

    return $read;
};

return $read([]) === []
    && $read(['app.php']) === [false]
    && $read(['vendor/a.php', 'app.php']) === [true, false]
    && $read(['main' => 'vendor/a.php', 7 => 'app.php']) === [true, false]
    && $read(new ArrayIterator(['vendor/a.php'])) === [true]
    && error_get_last() === null;
