<?php

namespace Inspect\WalkedCallbacks;

function stepped(int &$value, int|string $key): void
{
    $value = $value % 5 + strlen((string) $key);
}

/** @param-out float $value */
function halved(int &$value): void
{
    $value = $value / 2.0;
}

final class Marks
{
    public static function every(string &$value): void
    {
        $value .= '!';
    }

    /**
     * @param array<string, string> $texts
     *
     * @return array<string, string>
     */
    public function all(array $texts): array
    {
        array_walk($texts, $this->own(...));
        array_walk($texts, [$this, 'own']);

        return $texts;
    }

    private function own(string &$value): void
    {
        $value = ucfirst($value);
    }
}

/**
 * @param array<string, int> $map
 * @param array<string, string> $texts
 *
 * @return list<mixed>
 */
function named(array $map, array $texts): array
{
    $steps = $first = $second = $map;
    array_walk($steps, 'Inspect\WalkedCallbacks\stepped');
    array_walk($first, stepped(...));
    array_walk($second, 'Inspect\WalkedCallbacks\halved');
    array_walk($texts, [Marks::class, 'every']);

    return [$steps, $first, $second, $texts];
}

/**
 * @param array<string, int> $map
 *
 * @return list<mixed>
 */
function held(array $map, bool $other): array
{
    $label = static function (mixed &$value): void {
        $value = 'label';
    };
    $first = $second = $third = $map;
    array_walk($first, $label);
    if ($other) {
        $label = static function (mixed &$value): void {
            $value = 1.5;
        };
        array_walk($second, $label);
    }
    array_walk($third, $label);

    return [$first, $second, $third];
}

/**
 * @param array<string, int|list<int>> $nested
 * @param array{a: int, b: array{c: int, d?: string}} $shape
 * @param array<string, mixed> $unknown
 *
 * @return list<mixed>
 */
function leaves(array $nested, array $shape, array $unknown): array
{
    $texts = $nested;
    array_walk_recursive($nested, static function (int &$value): void {
        $value = $value > 0 ? 'more' : null;
    });
    array_walk_recursive($shape, static function (int|string &$value): void {
        $value = 1.5;
    });
    array_walk_recursive($unknown, static function (mixed &$value): void {
        $value = true;
    });
    array_walk_recursive($texts, 'Inspect\WalkedCallbacks\stepped');

    return [$nested, $shape, $unknown, $texts];
}
