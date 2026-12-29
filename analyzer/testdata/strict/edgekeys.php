<?php

declare(strict_types=1);

namespace EdgeKeys;

function text(?string $text): string
{
    return $text ?? 'none';
}

/** @param array<mixed> $items */
function current(array $items): string
{
    return text(key($items));
}

/** @param array<mixed> $items */
function first(array $items): string
{
    return text(array_key_first($items));
}

/** @param array<mixed> $items */
function last(array $items): string
{
    return text(array_key_last($items));
}

/** @param array<string, mixed> $items */
function named(array $items): string
{
    return text(key($items)) . text(array_key_first($items));
}

/** @param array<mixed> $items */
function spelled(array $items): string
{
    $key = array_key_first($items);
    return $key === null ? 'none' : (string) $key;
}

/** @param array<mixed> $items */
function item(array $items): mixed
{
    $key = array_key_last($items);
    return $key === null ? null : $items[$key];
}

/** @param array<mixed> $items */
function looped(array $items): int|string|null
{
    foreach ($items as $key => $_) {
        return $key;
    }
    return key($items);
}

echo spelled([5 => 'a']), ' ', named(['a' => 1]), "\n";
foreach ([current(...), first(...), last(...)] as $call) {
    try {
        echo $call(['a']), "\n";
    } catch (\TypeError $error) {
        echo $error->getMessage(), "\n";
    }
}
