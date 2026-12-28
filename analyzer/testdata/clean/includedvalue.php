<?php

namespace App\IncludedValue;

function title(): string
{
    $title = 'none';
    include __DIR__ . '/includedtitle.php';

    return $title === 'none' ? '' : $title;
}

function maybeTitle(bool $some): string
{
    if ($some) {
        include __DIR__ . '/includedtitle.php';
    }

    return $title ?? '';
}

function size(): int
{
    $config = require __DIR__ . '/includedreturns.php';
    if (isset($config['size']) && $config['size'] > 5) {
        return $config['size'];
    }

    return is_array($config) ? count($config) : 0;
}

function loaded(): bool
{
    return (require_once __DIR__ . '/includedreturns.php') === true;
}

function included(): bool
{
    return (bool) include __DIR__ . '/includedtitle.php';
}

/** @return list<string> */
function each(): array
{
    $out = [];
    foreach ([1, 2] as $i) {
        include __DIR__ . '/includedtitle.php';
        $out[] = $title . $i;
    }

    return $out;
}
