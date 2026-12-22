<?php

namespace NativeDocumentedArms;

/** @param string $id */
function after($id, bool $also): void
{
    $n = 0;
    if ($id === 1) {
        $n = 1;
    }
    echo $n;

    $m = 'none';
    if (is_string($id)) {
        $m = 'text';
    } elseif ($also) {
        $m = 'other';
    }
    echo $m;

    $k = 0;
    is_string($id) ? $k = 1 : $k = 2;
    echo $k;

    if ($also && is_string($id)) {
        return;
    }
    echo $also;
}

function native(string $id): void
{
    $n = 0;
    if (is_int($id)) {
        $n = 1;
    }
    echo $n;
}

/** @param string $id */
function returned($id): int
{
    $n = 0;
    if (!is_string($id)) {
        $n = 1;
        return $n;
    }
    return $n;
}

/** @param 'a'|'b' $kind */
function matched($kind, int $other): void
{
    $m = match ($kind) {
        'a' => 1,
        'c' => 3,
        'b' => 2,
    };
    echo $m;
    $t = match (true) {
        is_string($kind) => 'text',
        default => 'other',
    };
    echo $t;
    $s = 0;
    switch ($kind) {
        case 'a':
            $s = 1;
            break;
        case 'b':
            $s = 2;
            break;
    }
    echo $s;
    $w = 0;
    while ($kind === 5) {
        $w = $other;
    }
    echo $w;
}
