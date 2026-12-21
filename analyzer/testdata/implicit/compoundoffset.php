<?php

namespace App\Implicit\CompoundOffset;

function compound(mixed $sum, mixed $text, mixed $fallback, int $d): void
{
    $sum['total'] += $d;
    $text['label'] .= 'x';
    $fallback['value'] ??= $d;
}
