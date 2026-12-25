<?php

namespace Difftest\Verified;

function painted(int $width, int $height, string $extension): string
{
    $extension = in_array($extension, ['jpeg', 'png', 'gif'], true) ? $extension : 'jpeg';
    $image = imagecreatetruecolor($width, $height);
    ob_start();
    call_user_func("image{$extension}", $image);

    return (string) ob_get_clean();
}

try {
    @painted(100000, 100000, 'png');
} catch (\TypeError $e) {
    ob_end_clean();

    return str_contains($e->getMessage(), 'must be of type GdImage, false given');
}

return false;
