<?php

declare(strict_types=1);

$positions = static function (string $glob): array {
    $seen = [];
    $size = strlen($glob);
    for ($i = 0; $i < $size; ++$i) {
        if (isset($glob[$i + 2]) && '**' === $glob[$i + 1].$glob[$i + 2]) {
            $i += 2 + isset($glob[$i + 3]);
        }
        $seen[] = $i;
    }

    return $seen;
};

return $positions('/**') === [2]
    && $positions('/**/a') === [3, 4]
    && $positions('a/**/b/**') === [0, 4, 5, 8]
    && $positions('[a]') === [0, 1, 2]
    && array_filter($positions(str_repeat('/**/[a]', 1000)), is_int(...)) === $positions(str_repeat('/**/[a]', 1000));
