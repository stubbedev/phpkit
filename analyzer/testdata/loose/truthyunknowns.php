<?php

namespace Loose\Truthyunknowns;

/** @param array<mixed> $a */
function offset(array $a): void
{
    if (!$a['x']) {
        return;
    }
    if ($a['x']) {
        echo 1;
    }
}

function variable(mixed $v, mixed $w): void
{
    if (!$v) {
        return;
    }
    echo $v ? 1 : 2;
    if ($v === null || $v === false) {
        echo 3;
    }
    if (is_string($v)) {
        echo 4;
    }
    while ($w) {
        if (random_int(0, 1) === 1) {
            break;
        }
    }
}

if (random_int(0, 1) === 1) {
    $set = 5;
}
if ($set) {
    echo 1;
}

/** @param callable $next */
function advanced(mixed $rows, $next): void
{
    while ($rows->valid()) {
        $rows->next();
        if (!$rows->valid()) {
            break;
        }
        $rows->next();
        if ($rows->valid() === null || $rows->valid() == false) {
            echo 1;
        }
        echo match ($rows->valid()) {
            null, false => 2,
            default => 3,
        };
        echo match (true) {
            $rows->valid() === null => 4,
            default => 5,
        };
        echo $rows->valid() ?? 6;
        echo $rows->valid() ? 7 : 8;
        echo $rows->valid() ?: 9;
        $valid = $rows->valid();
        if ($valid) {
            echo 10;
        }
        if ($valid === null) {
            echo 11;
        }
    }
    if ($next()) {
        echo $next() ? 12 : 13;
    }
    if ($rows->current()['id'] && $rows->current()->id) {
        $rows->next();
        echo $rows->current()['id'] ? 14 : 15;
        echo $rows->current()->id === null ? 16 : 17;
    }
    if (!$rows->valid()) {
        $rows->rewind();
        echo $rows->valid() ? 18 : 19;
    }
    if ($rows->error() !== null) {
        $rows->clear();
        echo $rows->error() === null ? 20 : 21;
    }
}
