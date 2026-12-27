<?php

namespace Inspect\WidenedInts;

/** @param int<0, max>|null $left */
function countedDown(?int $left, int $steps): ?int
{
    while ($steps-- > 0) {
        if ($left !== null) {
            $left--;
        }
    }

    return $left;
}

function countedDownByTen(): ?int
{
    return countedDown(0, 10);
}

/** @param int<min, 0>|null $left */
function countedUp(?int $left, int $steps): ?int
{
    while ($steps-- > 0) {
        if ($left !== null) {
            $left++;
        }
    }

    return $left;
}

function countedUpByTen(): ?int
{
    return countedUp(0, 10);
}

/** @param int<0, max>|string $left */
function besideText(int|string $left, int $steps): int|string
{
    while ($steps-- > 0) {
        if (is_int($left)) {
            $left--;
        }
    }

    return $left;
}

function besideTextByTen(): int|string
{
    return besideText(0, 10);
}

/** @param int<0, max>|list<string> $left */
function besideList(int|array $left, int $steps): int|array
{
    while ($steps-- > 0) {
        if (is_int($left)) {
            $left--;
        }
    }

    return $left;
}

function besideListByTen(): int|array
{
    return besideList(0, 10);
}

/** @param int<0, max>|float $left */
function besideFloat(int|float $left, int $steps): int|float
{
    while ($steps-- > 0) {
        if (is_int($left)) {
            $left--;
        }
    }

    return $left;
}

function besideFloatByTen(): int|float
{
    return besideFloat(0, 10);
}

/**
 * @param array{n: int<0, max>, m: int<min, 0>|null} $left
 * @return array{n: int, m: int|null}
 */
function inItems(array $left, int $steps): array
{
    while ($steps-- > 0) {
        $left['n']--;
        if ($left['m'] !== null) {
            $left['m']++;
        }
    }

    return $left;
}

/** @return array{n: int, m: int|null} */
function inItemsByTen(): array
{
    return inItems(['n' => 0, 'm' => 0], 10);
}

/**
 * @param array<string, int<0, max>|null> $left
 * @return array<string, int|null>
 */
function inValues(array $left, int $steps): array
{
    while ($steps-- > 0) {
        foreach ($left as $key => $value) {
            if ($value !== null) {
                $left[$key] = $value - 1;
            }
        }
    }

    return $left;
}

/** @return array<string, int|null> */
function inValuesByTen(): array
{
    return inValues(['n' => 0, 'm' => null], 10);
}
