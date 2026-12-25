<?php

namespace Difftest\Verified;

function imageExtension(string $extension): string
{
    return in_array($extension, ['jpeg', 'png', 'gif', 'webp', 'wbmp', 'bmp'])
        ? strtolower($extension)
        : 'jpeg';
}

foreach (['jpeg', 'png', 'gif', 'webp', 'wbmp', 'bmp'] as $extension) {
    $cased = [$extension, strtoupper($extension), ucfirst($extension)];
    foreach ($cased as $given) {
        if (imageExtension($given) !== ($given === $extension ? $given : 'jpeg')) {
            return false;
        }
    }
}

return true;
