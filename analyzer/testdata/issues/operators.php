<?php

namespace App\Operators;

/**
 * @param non-empty-string $name
 * @param numeric-string $number
 */
function operate(string $text, string $name, string $number, int $count, ?\Exception $maybe, object $any, \Exception $error): void
{
    echo +$text;
    echo -$name;
    echo +$number;
    echo -$count;
    echo ~$text;
    echo 1 - $text;
    echo $number * 2;
    if ($count > 1) {
        throw $maybe;
    }
    if ($count > 2) {
        throw $any;
    }
    throw $error;
}

/** @param array{id: int, name: string|null} $row */
function coalesce(array $row, string $text, ?string $maybe): string
{
    $set = 'value';
    echo $set ?? 'never';
    echo $maybe ?? 'fine';
    echo $row['id'] ?? 0;
    echo $row['name'] ?? 'nullable';
    echo $row['missing'] ?? 'absent';
    echo strtolower($text) ?? 'call';
    return $undefined ?? 'undefined';
}

class Defaults
{
    /** @var non-empty-array<int, string> */
    public array $environments = [];

    public float $ratio = 1;

    /** @param int $depth */
    public function flatten($depth = INF, int $count = 0, ?string $name = null): void
    {
    }
}

/**
 * @param array<string, int> $map
 * @param string|array<string> $either
 */
function keys(array $map, float $ratio, $either, string $name, int $index): void
{
    echo $map[$ratio];
    echo $map[$either];
    echo $map[$name];
    echo $map[$index + 1];
    echo substr_replace($name, '-', 1) . strtr($name, 'a', 'b');
}
